package tahoe

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReducedMotionLensFrames(t *testing.T) {
	var target, x, swell float32
	pressed := false
	tester := ui.NewTester(func(c *ui.Context) {
		x, swell = lensMotion(c, ui.Box(c.Key("lens")), target, false, pressed)
	}, 120, 50)
	tester.SetPreferences(ui.Preferences{ReduceMotion: true})
	for _, elapsed := range []time.Duration{0, 16 * time.Millisecond, time.Second} {
		target = 38
		pressed = true
		tester.Advance(elapsed)
		tester.Frame()
		if x != target || swell != 0 {
			t.Fatalf("at %v: x=%v swell=%v", elapsed, x, swell)
		}
	}
}

func TestSegmentClickKeepsLensPositionUntilRelease(t *testing.T) {
	labels := []string{"First", "Second", "Last"}
	for _, control := range []func(*ui.Context, string, int, []string) int{Segmented, CompactSegmented} {
		selected := 0
		tester := ui.NewTester(func(c *ui.Context) {
			if next := control(c, "Filter", selected, labels); next >= 0 {
				selected = next
			}
		}, 320, 80)
		tester.SetDark(true)
		first, firstFound := tester.Find(labels[0])
		last, lastFound := tester.Find(labels[2])
		if !firstFound || !lastFound {
			t.Fatal("missing filter segments")
		}
		xFirst, xLast := first.X+first.W/2, last.X+last.W/2
		row := int(first.Y + 5)
		lensAtFirst := func() bool {
			frame := tester.Image()
			return frame.RGBAAt(int(xFirst), row).R > frame.RGBAAt(int(xLast), row).R
		}
		if !lensAtFirst() {
			t.Fatal("lens did not start at the first segment")
		}
		y := last.Y + last.H/2
		tester.Press(xLast, y)
		tester.Advance(17 * time.Millisecond)
		if selected != 0 || !lensAtFirst() {
			t.Fatal("press on another segment moved the lens or committed selection")
		}
		tester.Release(xLast, y)
		if selected != 2 || !lensAtFirst() {
			t.Fatal("release did not commit the selection from the lens's previous position")
		}
		tester.Advance(2 * time.Second)
		if lensAtFirst() || tester.FramePending() {
			t.Fatal("lens did not settle on the selected segment")
		}
	}
}

func TestSegmentLargeLabelAndDrag(t *testing.T) {
	for _, control := range []func(*ui.Context, string, int, []string) int{Segmented, CompactSegmented} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			selected, changes := 0, 0
			tester := ui.NewTester(func(c *ui.Context) {
				if n := control(c, "Playback", selected, []string{"循环", "播完一遍"}); n >= 0 {
					changes++
					selected = n
				}
			}, 400, 100)
			tester.SetDirection(direction)
			tester.SetPreferences(ui.Preferences{TextScale: 1.5})
			tester.Frame()
			group, ok := tester.Access("Playback")
			if !ok || group.Role != ui.RoleRadioGroup {
				t.Fatalf("Playback group: %+v", group)
			}
			checkRadios := func() {
				t.Helper()
				for i, label := range []string{"循环", "播完一遍"} {
					info, ok := tester.Access(label)
					if !ok || info.Role != ui.RoleRadio || info.Checked != (i == selected) {
						t.Fatalf("%s: %+v; selected=%d", label, info, selected)
					}
				}
			}
			checkRadios()
			a, ok := tester.Find("循环")
			b, found := tester.Find("播完一遍")
			if !ok || !found || (b.X < a.X+a.W && a.X < b.X+b.W) || b.W < 4*11*1.5+18 || b.X+b.W > 400 {
				t.Fatalf("label bounds %v %v", a, b)
			}
			x, y := a.X+a.W/2, a.Y+a.H/2
			end := b.X + b.W/2
			tester.Press(x, y)
			tester.Move(end, y)
			if selected != 0 || changes != 0 {
				t.Fatal("drag committed before release")
			}
			tester.Release(end, y)
			tester.Frame()
			if selected != 1 || changes != 1 {
				t.Fatalf("drag selected=%d changes=%d", selected, changes)
			}
			checkRadios()
			tester.Press(x, y)
			tester.Move(x+1, y)
			tester.Release(x+1, y)
			tester.Frame()
			if selected != 0 || changes != 2 {
				t.Fatalf("tap selected=%d changes=%d", selected, changes)
			}
			key := ui.KeyRight
			if direction == ui.RightToLeft {
				key = ui.KeyLeft
			}
			tester.Key(0, key)
			tester.Frame()
			if selected != 1 || changes != 3 {
				t.Fatalf("arrow selected=%d changes=%d", selected, changes)
			}
			checkRadios()
		}
	}
}
