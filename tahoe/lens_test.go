package tahoe

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func center(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func TestSegmentedCentersLensAndLabels(t *testing.T) {
	for _, tc := range []struct {
		name    string
		scale   float32
		compact bool
	}{
		{"standard", 1, false},
		{"large-text", 1.5, false},
		{"compact", 1, true},
		{"compact-large-text", 1.5, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const deviceScale = 2
			tt := ui.NewTesterWith(func() {
				SegmentedControl(ui.NewSignal(0), SegmentedOptions{
					Key: "layout", Label: "Layout", Labels: []string{"Follow System", "Grid", "List", "Filmstrip"},
					FillWidth: true, Compact: tc.compact,
				})
			}, 560, 80, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{TextScale: tc.scale}})
			tt.SetScale(deviceScale)
			tt.Advance(time.Second)
			track, trackFound := tt.Find("Layout")
			radio, radioFound := tt.Find("Follow System")
			if !trackFound || !radioFound {
				t.Fatal("missing track or selected radio")
			}

			frame := tt.Image()
			x := int(center(radio).X * deviceScale)
			// Scan inside the 1-point track border so the rim cannot
			// be mistaken for the brighter solid idle lens.
			insideTop := int((track.Y + 1) * deviceScale)
			insideBottom := int((track.Y + track.H - 1) * deviceScale)
			top, bottom := insideBottom, insideTop
			for y := insideTop; y < insideBottom; y++ {
				if frame.RGBAAt(x, y).R >= 75 {
					top, bottom = min(top, y), y+1
				}
			}
			topGap, bottomGap := top-insideTop, insideBottom-bottom
			t.Logf("lens clearances inside the rim at 2x: top=%dpx bottom=%dpx", topGap, bottomGap)
			if bottom <= top || math.Abs(float64(topGap-bottomGap)) > 1 {
				t.Fatalf("expected centered lens, got top=%dpx bottom=%dpx", topGap, bottomGap)
			}
			if delta := center(radio).Y - center(track).Y; math.Abs(float64(delta)) > .05 {
				t.Fatalf("radio center is shifted %gpt from the track center", delta)
			}
		})
	}
}

func TestReducedMotionLensFrames(t *testing.T) {
	value := ui.NewSignal(float32(0))
	pressed := ui.NewSignal(false)
	var x, swell *ui.Animated
	tester := ui.NewTesterWith(func() {
		x = ui.NewAnimated(0, ui.Smooth)
		followLens(x, value.Get, pressed.Get)
		swell = lensSwell(pressed, x, value.Get, ui.Current().Preferences)
	}, 120, 50, ui.TesterOptions{ReduceMotion: true})
	for _, elapsed := range []time.Duration{0, 16 * time.Millisecond, time.Second} {
		value.Set(38)
		pressed.Set(true)
		tester.Advance(elapsed)
		if x.Peek() != value.Peek() || swell.Peek() != 0 {
			t.Fatalf("at %v: x=%v swell=%v", elapsed, x.Peek(), swell.Peek())
		}
	}
}

func TestLensSpringKeepsPointerVelocity(t *testing.T) {
	type motion struct {
		target   float32
		dragging bool
	}
	state := ui.NewSignal(motion{dragging: true})
	var x *ui.Animated
	tt := ui.NewTester(func() {
		x = ui.NewAnimated(0, ui.Smooth)
		followLens(x, func() float32 { return state.Get().target }, func() bool { return state.Get().dragging })
	}, 120, 50)
	state.Set(motion{target: 20, dragging: true})
	tt.Advance(16 * time.Millisecond)
	state.Set(motion{target: 40, dragging: true})
	if velocity := x.Velocity(); velocity <= 0 {
		t.Fatalf("drag did not establish a positive velocity: %g", velocity)
	}
	state.Set(motion{target: 35})
	if velocity := x.Velocity(); velocity <= 0 {
		t.Fatalf("release replaced pointer velocity with direction to the snap target: %g", velocity)
	}
	tt.Advance(2 * time.Second)
	if x.Peek() != 35 || !x.Settled() {
		t.Fatalf("lens did not settle at 35pt: x=%g settled=%t", x.Peek(), x.Settled())
	}
}

func TestSegmentedKeyboardFocusFollowsPill(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		WithTheme(Config{Appearance: Dark, Accent: s.RGB(24, 140, 255)}, func() {
			Segmented("Layout", ui.NewSignal(0), []string{"Grid", "List", "Filmstrip"})
		})
	}, 400, 80, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{TextScale: 1.5}})
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyTab)
	item, ok := tt.AccessByRole(ui.RoleRadio, "Grid")
	if !ok || !item.Focused {
		t.Fatalf("Tab did not focus the selected pill: %+v", item)
	}
	frame := tt.Image()
	isRing := func(x, y int) bool {
		pixel := frame.RGBAAt(x, y)
		return pixel.B > 180 && int(pixel.B)-int(pixel.R) > 90
	}
	x, y := int(item.Bounds.X), int(item.Bounds.Y)
	mid := int(center(item.Bounds).X)
	if !isRing(mid, y-1) {
		t.Fatal("no focus ring along the middle of the pill")
	}
	for dy := -3; dy < 3; dy++ {
		for dx := -3; dx < 3; dx++ {
			if isRing(x+dx, y+dy) {
				t.Fatalf("focus color entered the pill's empty corner at %d,%d", x+dx, y+dy)
			}
		}
	}
	saveEvidence(t, tt, "segmented-keyboard-focus-en-dark-150")
}

func TestSegmentClickKeepsLensPositionUntilRelease(t *testing.T) {
	for _, control := range []func(string, *ui.Signal[int], []string) ui.Element{Segmented, CompactSegmented} {
		selected := ui.NewSignal(0)
		tester := ui.NewTesterWith(func() { control("Filter", selected, []string{"First", "Second", "Last"}) },
			320, 80, ui.TesterOptions{Dark: true})
		tester.Advance(time.Second)
		first, firstFound := tester.Find("First")
		last, lastFound := tester.Find("Last")
		if !firstFound || !lastFound {
			t.Fatal("missing filter segments")
		}
		xFirst, xLast := int(center(first).X), int(center(last).X)
		row := int(first.Y + 4)
		lensAtFirst := func() bool {
			frame := tester.Image()
			return frame.RGBAAt(xFirst, row).R > frame.RGBAAt(xLast, row).R
		}
		if !lensAtFirst() {
			t.Fatal("lens did not start at the first segment")
		}
		tester.Press(center(last), 0)
		tester.Advance(17 * time.Millisecond)
		if selected.Peek() != 0 || !lensAtFirst() {
			t.Fatal("press on another segment moved the lens or committed selection")
		}
		tester.Release(center(last))
		if selected.Peek() != 2 || !lensAtFirst() {
			t.Fatal("release did not commit the selection from the lens's previous position")
		}
		tester.Advance(2 * time.Second)
		if lensAtFirst() {
			t.Fatal("lens did not settle on the selected segment")
		}
	}
}

func TestSegmentLargeLabelAndDrag(t *testing.T) {
	for _, control := range []func(string, *ui.Signal[int], []string) ui.Element{Segmented, CompactSegmented} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			selected, changes := ui.NewSignal(0), 0
			labels := []string{"循环", "播完一遍"}
			tester := ui.NewTesterWith(func() {
				control("Playback", selected, labels).OnChange(func() { changes++ })
			}, 400, 100, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 1.5}})
			tester.SetDirection(direction)
			tester.Advance(time.Second)
			group, ok := tester.AccessNamed("Playback")
			if !ok || group.Role != ui.RoleRadioGroup {
				t.Fatalf("Playback group: %+v", group)
			}
			checkRadios := func() {
				t.Helper()
				for i, label := range labels {
					info, ok := tester.AccessNamed(label)
					if !ok || info.Role != ui.RoleRadio || info.Checked != (i == selected.Peek()) {
						t.Fatalf("%s: %+v; selected=%d", label, info, selected.Peek())
					}
				}
			}
			checkRadios()
			a, ok := tester.Find(labels[0])
			b, found := tester.Find(labels[1])
			if !ok || !found || (b.X < a.X+a.W && a.X < b.X+b.W) || b.W < 4*11*1.5+18 || b.X+b.W > 400 {
				t.Fatalf("label bounds %v %v", a, b)
			}
			start, end := center(a), center(b)
			tester.Press(start, 0)
			tester.MoveTo(end)
			if selected.Peek() != 0 || changes != 0 {
				t.Fatal("drag committed before release")
			}
			tester.Release(end)
			if selected.Peek() != 1 || changes != 1 {
				t.Fatalf("drag selected=%d changes=%d", selected.Peek(), changes)
			}
			checkRadios()
			tester.Advance(time.Second)
			tester.Press(start, 0)
			moved := ui.Point{X: start.X + 1, Y: start.Y}
			tester.MoveTo(moved)
			tester.Release(moved)
			if selected.Peek() != 0 || changes != 2 {
				t.Fatalf("tap selected=%d changes=%d", selected.Peek(), changes)
			}
			key := ui.KeyRight
			if direction == ui.RightToLeft {
				key = ui.KeyLeft
			}
			tester.Key(0, key)
			if selected.Peek() != 1 || changes != 3 {
				t.Fatalf("arrow selected=%d changes=%d", selected.Peek(), changes)
			}
			checkRadios()
		}
	}
}

func TestSwitchDraggingCancelAndWhiteRest(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		Switch("sync", on, "Sync").Style(s.Width(120))
	}, 160, 60, ui.TesterOptions{Dark: true})
	p, _ := tt.Find("Sync")
	start := ui.Point{X: p.X + p.W - 34, Y: p.Y + p.H/2}
	end := ui.Point{X: start.X + 22, Y: start.Y}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	at := func(p ui.Point) color.RGBA { return tt.Image().RGBAAt(int(p.X), int(p.Y)) }
	if got := at(start); got != white {
		t.Fatalf("idle knob pixel = %v", got)
	}
	tt.Press(start, 0)
	tt.MoveTo(end)
	if on.Peek() || at(start) == white {
		t.Fatal("knob did not move before the selection committed")
	}
	tt.CancelPress()
	tt.Advance(time.Second)
	if on.Peek() || at(start) != white {
		t.Fatal("cancel did not restore the original knob")
	}
	tt.Drag(start, end)
	tt.Advance(time.Second)
	if !on.Peek() || at(end) != white {
		t.Fatal("drag did not commit to white resting knob at the other side")
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() {
		t.Fatal("Space did not toggle")
	}
}
