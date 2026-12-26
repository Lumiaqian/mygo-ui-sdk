package behaviors_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Lumiaqian/mygo-ui-sdk/behaviors"
	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
)

func TestSegmentedTrackKeyboardAndRTL(t *testing.T) {
	selected := ui.NewSignal(0)
	labels := []string{"Day", "Week", "Month"}

	tester := ui.NewTester(func() {
		res := behaviors.SegmentedTrack(selected, behaviors.SegmentedTrackOptions{
			Label:        "Period",
			Labels:       labels,
			SegmentWidth: 80,
			Padding:      4,
		})
		res.Track.Key("period").Style(s.Width(248), s.Height(32)).Children(func() {
			for _, lb := range labels {
				ui.Text(lb)
			}
		})
	}, 400, 120)

	uitest.AssertAgentReady(t, tester, uitest.AuditOptions{
		RequiredLabels:   []string{"Period"},
		RequireFocusable: true,
	})

	// Tab to track and navigate with arrows, End, Home.
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("Period") {
		t.Fatalf("expected Period focused")
	}
	tester.Key(0, ui.KeyRight)
	if selected.Peek() != 1 {
		t.Fatalf("KeyRight: got %d, want 1", selected.Peek())
	}
	tester.Key(0, ui.KeyEnd)
	if selected.Peek() != 2 {
		t.Fatalf("KeyEnd: got %d, want 2", selected.Peek())
	}
	tester.Key(0, ui.KeyHome)
	if selected.Peek() != 0 {
		t.Fatalf("KeyHome: got %d, want 0", selected.Peek())
	}

	// Verify RTL reverses Left/Right direction.
	tester.SetDirection(ui.RightToLeft)
	tester.Frame()
	tester.Key(0, ui.KeyLeft)
	if selected.Peek() != 1 {
		t.Fatalf("RTL KeyLeft: got %d, want 1", selected.Peek())
	}
	tester.Key(0, ui.KeyRight)
	if selected.Peek() != 0 {
		t.Fatalf("RTL KeyRight: got %d, want 0", selected.Peek())
	}

	// Verify accessible Value tracks selected label.
	info, ok := tester.AccessNamed("Period")
	if !ok || info.Value != "Day" {
		t.Fatalf("Access(Period): ok=%v value=%q, want Day", ok, info.Value)
	}
}

func TestSegmentedGroupAgentReadyAndKeyboard(t *testing.T) {
	selected := ui.NewSignal(0)
	labels := []string{"2x", "2.5x", "3x"}

	tester := ui.NewTester(func() {
		seg := behaviors.SegmentedGroup(selected, behaviors.SegmentedGroupOptions{
			Label:  "Zoom",
			Labels: labels,
		})
		seg.Track.Key("zoom").Style(s.Gap(4)).Children(func() {
			for _, lb := range labels {
				seg.Segment().Style(s.Padding(4, 8)).Children(func() {
					ui.Text(lb)
				})
			}
		})
	}, 400, 100)

	uitest.AssertAgentReady(t, tester, uitest.AuditOptions{
		RequiredLabels:   []string{"Zoom", "2x", "2.5x", "3x"},
		RequireFocusable: true,
	})

	if err := tester.Click("3x"); err != nil {
		t.Fatalf("click 3x: %v", err)
	}
	if selected.Peek() != 2 {
		t.Fatalf("after click 3x: got %d, want 2", selected.Peek())
	}
}

func TestSwitchTrackToggle(t *testing.T) {
	on := ui.NewSignal(false)
	tester := ui.NewTester(func() {
		res := behaviors.SwitchTrack(on, behaviors.SwitchTrackOptions{
			Label: "Auto Sync",
			Min:   3,
			Max:   20,
		})
		res.Switch.Key("sync").Style(s.Width(50), s.Height(28))
	}, 200, 80)

	uitest.AssertAgentReady(t, tester, uitest.AuditOptions{
		RequiredLabels:   []string{"Auto Sync"},
		RequireFocusable: true,
	})
	if err := tester.Click("Auto Sync"); err != nil {
		t.Fatalf("click switch: %v", err)
	}
	if !on.Peek() {
		t.Fatalf("expected switch on after click")
	}
}

func TestToolbarRovingFocusAndRoles(t *testing.T) {
	activeTool := ui.NewSignal("Rect")
	activeColor := ui.NewSignal("Red")

	tester := ui.NewTester(func() {
		tb := behaviors.Toolbar(behaviors.ToolbarOptions{
			Label: "Annotation Tools",
		})
		tb.Root.Key("annotate").Style(s.Gap(4)).Children(func() {
			for _, name := range []string{"Rect", "Arrow"} {
				tb.Toggle(name, func() bool { return activeTool.Get() == name }, behaviors.ToolbarItemOptions{
					Tooltip: name + " tool",
				}).Key(name).Style(s.Width(40), s.Height(28)).OnClick(func() { activeTool.Set(name) })
			}
			for _, col := range []string{"Red", "Blue"} {
				tb.RadioItem(col, func() bool { return activeColor.Get() == col }, behaviors.ToolbarItemOptions{}).
					Key("col-"+col).Style(s.Width(20), s.Height(20)).OnClick(func() { activeColor.Set(col) })
			}
		})
	}, 400, 100)

	uitest.AssertAgentReady(t, tester, uitest.AuditOptions{
		RequiredLabels:   []string{"Annotation Tools", "Rect", "Arrow", "Red", "Blue"},
		RequireFocusable: true,
	})
	uitest.AssertThemeParity(t, tester, uitest.AuditOptions{RequireFocusable: true})
	uitest.AssertDirectionParity(t, tester, uitest.AuditOptions{RequireFocusable: true})

	// MyGo 1.0's toolbar enters at the first control, then remembers focus.
	// The checked-first rule applies to radio groups and tab lists.
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("Rect") {
		t.Fatalf("expected Tab to enter at Rect")
	}
	tester.Key(0, ui.KeyHome)
	uitest.AssertRovingFocus(t, tester, ui.Horizontal, []string{"Rect", "Arrow", "Red", "Blue"})

	if err := tester.Click("Blue"); err != nil {
		t.Fatalf("click Blue: %v", err)
	}
	if activeColor.Peek() != "Blue" {
		t.Fatalf("activeColor=%q, want Blue", activeColor.Peek())
	}
	blueInfo, ok := tester.AccessNamed("Blue")
	if !ok || blueInfo.Role != ui.RoleRadio || !blueInfo.Checked {
		t.Fatalf("Blue access info: ok=%v role=%v checked=%v", ok, blueInfo.Role, blueInfo.Checked)
	}
}

func TestPlaceFloatingFlipClampAndRTL(t *testing.T) {
	vp := image.Rect(0, 0, 800, 600)
	size := image.Pt(200, 40)

	// Fits below anchor, aligned to End.
	res := behaviors.PlaceFloating(vp, image.Rect(300, 100, 500, 200), size, behaviors.PlacementOptions{
		PreferredSide:  behaviors.SideBottom,
		Align:          behaviors.AlignEnd,
		Gap:            8,
		InsideFallback: true,
	})
	if res.Side != behaviors.SideBottom || res.Flipped || res.Point != image.Pt(300, 208) {
		t.Fatalf("below: got %+v", res)
	}

	// Overflows bottom -> flips above.
	res = behaviors.PlaceFloating(vp, image.Rect(300, 500, 500, 580), size, behaviors.PlacementOptions{
		PreferredSide:  behaviors.SideBottom,
		Align:          behaviors.AlignEnd,
		Gap:            8,
		InsideFallback: true,
	})
	if res.Side != behaviors.SideTop || !res.Flipped || res.Point.Y != 452 {
		t.Fatalf("flip top: got %+v", res)
	}

	// Neither below nor above fits -> falls back inside anchor.
	res = behaviors.PlaceFloating(vp, image.Rect(100, 10, 500, 590), size, behaviors.PlacementOptions{
		PreferredSide:  behaviors.SideBottom,
		Align:          behaviors.AlignEnd,
		Gap:            8,
		InsideFallback: true,
	})
	if res.Point.Y != 542 {
		t.Fatalf("inside fallback: got %+v, want Y=542", res)
	}

	// RTL flips AlignEnd -> AlignStart.
	resRTL := behaviors.PlaceFloating(vp, image.Rect(300, 100, 600, 200), size, behaviors.PlacementOptions{
		PreferredSide: behaviors.SideBottom,
		Align:         behaviors.AlignEnd,
		Gap:           8,
		Direction:     ui.RightToLeft,
	})
	if resRTL.Point.X != 300 {
		t.Fatalf("RTL AlignEnd->Start: got X=%d, want 300", resRTL.Point.X)
	}
}

func TestOnDismissEscapeAndOutside(t *testing.T) {
	open := ui.NewSignal(true)
	var reason behaviors.DismissReason
	tester := ui.NewTester(func() {
		ui.Show(open, func() {
			panel := ui.Box().Key("panel").Style(s.Position(s.Absolute), s.Top(40), s.Left(40), s.Width(120), s.Height(80))
			behaviors.OnDismiss(panel, behaviors.DismissOptions{}, func(r behaviors.DismissReason) {
				open.Set(false)
				reason = r
			})
		})
	}, 400, 300)
	tester.Key(0, ui.KeyEscape)
	if open.Peek() || reason != behaviors.DismissEscape {
		t.Fatalf("Escape dismiss: open=%v reason=%v", open.Peek(), reason)
	}
	open.Set(true)
	reason = behaviors.DismissNone
	tester.Frame()
	tester.ClickAt(ui.Point{X: 10, Y: 10})
	if open.Peek() || reason != behaviors.DismissOutsidePress {
		t.Fatalf("Outside dismiss: open=%v reason=%v", open.Peek(), reason)
	}
}

func TestNavListVerticalHorizontalRTLAndTypingGuard(t *testing.T) {
	selected := ui.NewSignal(0)
	labels := []string{"Library", "Playlist", "Settings"}
	query := ui.NewSignal("")

	tester := ui.NewTester(func() {
		ui.Row().Style(s.Gap(12)).Children(func() {
			nav := behaviors.NavList(selected, len(labels), behaviors.NavListOptions{
				Label: "Sections",
			})
			nav.Root.Style(s.Gap(4)).Children(func() {
				for i, lb := range labels {
					nav.Item(i, lb).Key(lb).Style(s.Width(100), s.Height(28)).Children(func() {
						ui.Text(lb)
					})
				}
			})
			ui.TextInput(query).Key("search").Style(s.Width(120)).Label("Search")
		})
	}, 400, 160)

	uitest.AssertAgentReady(t, tester, uitest.AuditOptions{
		RequiredLabels:      []string{"Sections"},
		RequiredInteractive: []string{"Library", "Playlist", "Settings", "Search"},
		RequireFocusable:    true,
	})
	uitest.AssertThemeParity(t, tester, uitest.AuditOptions{RequireFocusable: true})

	if info, ok := tester.AccessNamed("Sections"); !ok || info.Role != ui.RoleTabList {
		t.Fatalf("Sections info=%+v ok=%v, want RoleTabList", info, ok)
	}
	if info, ok := tester.AccessNamed("Library"); !ok || info.Role != ui.RoleTab || !info.Selected {
		t.Fatalf("Library info=%+v ok=%v, want selected RoleTab", info, ok)
	}

	if err := tester.Click("Settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	if selected.Peek() != 2 {
		t.Fatalf("after click Settings: selected=%d, want 2", selected.Peek())
	}
	tester.Key(0, ui.KeyDown) // clamped at end
	if selected.Peek() != 2 {
		t.Fatalf("KeyDown at end: selected=%d, want 2", selected.Peek())
	}
	tester.Key(0, ui.KeyHome)
	if !tester.Focused("Library") {
		t.Fatal("Home should also move keyboard focus to Library")
	}
	if selected.Peek() != 0 {
		t.Fatalf("KeyHome: selected=%d, want 0", selected.Peek())
	}
	tester.Key(0, ui.KeyEnd)
	if selected.Peek() != 2 {
		t.Fatalf("KeyEnd: selected=%d, want 2", selected.Peek())
	}

	// Typing in a text input suppresses NavList arrow navigation.
	if err := tester.Click("Search"); err != nil {
		t.Fatalf("click Search: %v", err)
	}
	tester.Key(0, ui.KeyUp)
	if selected.Peek() != 2 {
		t.Fatalf("KeyUp while typing changed selected to %d", selected.Peek())
	}

	// Horizontal RTL mirrors Left/Right.
	hSel := ui.NewSignal(0)
	hTester := ui.NewTester(func() {
		nav := behaviors.NavList(hSel, len(labels), behaviors.NavListOptions{
			Label:       "Tabs",
			Orientation: ui.Horizontal,
		})
		nav.Root.Style(s.Gap(4)).Children(func() {
			for i, lb := range labels {
				nav.Item(i, lb).Key(lb).Style(s.Width(80), s.Height(28))
			}
		})
	}, 360, 80)
	hTester.SetDirection(ui.RightToLeft)
	hTester.Frame()
	hTester.Key(0, ui.KeyTab)
	hTester.Key(0, ui.KeyLeft)
	if !hTester.Focused("Playlist") {
		t.Fatal("RTL left should move keyboard focus to Playlist")
	}
	if hSel.Peek() != 1 {
		t.Fatalf("RTL KeyLeft: hSel=%d, want 1", hSel.Peek())
	}
	hTester.Key(0, ui.KeyRight)
	if hSel.Peek() != 0 {
		t.Fatalf("RTL KeyRight: hSel=%d, want 0", hSel.Peek())
	}
}

func TestRadioGroupRovingFocusAndSelection(t *testing.T) {
	chosen := ui.NewSignal("Blue")
	choices := []string{"Auto", "Blue", "Purple"}

	tester := ui.NewTester(func() {
		rg := behaviors.RadioGroup(behaviors.RadioGroupOptions{
			Label: "Accent Color",
		})
		rg.Root.Key("accent").Style(s.Gap(6)).Children(func() {
			for _, name := range choices {
				rg.Item(name, func() bool { return chosen.Get() == name }, behaviors.RadioItemOptions{Tooltip: name}).
					Key(name).Style(s.Width(48), s.Height(24)).OnClick(func() { chosen.Set(name) })
			}
		})
	}, 360, 80)

	uitest.AssertAgentReady(t, tester, uitest.AuditOptions{
		RequiredLabels:      []string{"Accent Color"},
		RequiredInteractive: choices,
		RequireFocusable:    true,
	})
	uitest.AssertThemeParity(t, tester, uitest.AuditOptions{RequireFocusable: true})
	uitest.AssertDirectionParity(t, tester, uitest.AuditOptions{RequireFocusable: true})

	if info, ok := tester.AccessNamed("Accent Color"); !ok || info.Role != ui.RoleRadioGroup {
		t.Fatalf("Accent Color info=%+v ok=%v, want RoleRadioGroup", info, ok)
	}

	// Tab lands on checked radio ("Blue"); Home jumps to first item and roving traverses all.
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("Blue") {
		t.Fatalf("expected Tab to land on checked radio Blue")
	}
	tester.Key(0, ui.KeyHome)
	uitest.AssertRovingFocus(t, tester, ui.Horizontal, choices)

	if err := tester.Click("Purple"); err != nil {
		t.Fatalf("click Purple: %v", err)
	}
	if chosen.Peek() != "Purple" {
		t.Fatalf("chosen=%q, want Purple", chosen.Peek())
	}
	if info, ok := tester.AccessNamed("Purple"); !ok || info.Role != ui.RoleRadio || !info.Checked {
		t.Fatalf("Purple info=%+v ok=%v, want checked RoleRadio", info, ok)
	}
}
