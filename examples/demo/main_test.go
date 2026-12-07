package demo_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Lumiaqian/mygo-ui-sdk/behaviors"
	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
)

func TestInspectorDemoView(t *testing.T) {
	mode := ui.NewSignal(0)
	autoSave := ui.NewSignal(true)
	activeTool := ui.NewSignal("Rect")
	swatch := ui.NewSignal("Red")

	view := func() {
		c := ui.Current()
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			seg := behaviors.SegmentedTrack(mode, behaviors.SegmentedTrackOptions{
				Label:        "Capture Mode",
				Labels:       []string{"Region", "Window", "Scroll"},
				SegmentWidth: 72,
				Padding:      3,
			})
			seg.Track.Key("mode").Style(s.Width(222), s.Height(30)).Children(func() {
				for _, lb := range []string{"Region", "Window", "Scroll"} {
					ui.Text(lb)
				}
			})

			sw := behaviors.SwitchTrack(autoSave, behaviors.SwitchTrackOptions{
				Label: "Auto Save",
				Min:   3,
				Max:   20,
			})
			sw.Switch.Key("autosave").Style(s.Width(50), s.Height(28))

			pos := behaviors.PlaceFloating(
				image.Rect(0, 0, 640, 480),
				image.Rect(100, 100, 420, 260),
				image.Pt(240, 36),
				behaviors.PlacementOptions{
					PreferredSide:  behaviors.SideBottom,
					Align:          behaviors.AlignEnd,
					Gap:            8,
					Direction:      ui.Untrack(c.Direction),
					InsideFallback: true,
				},
			)

			tb := behaviors.Toolbar(behaviors.ToolbarOptions{
				Label: "Tools",
			})
			tb.Root.Key("toolbar").Style(s.Position(s.Absolute), s.Left(pos.Point.X), s.Top(pos.Point.Y), s.Gap(6)).Children(func() {
				for _, tool := range []string{"Rect", "Arrow"} {
					tb.Toggle(tool, func() bool { return activeTool.Get() == tool }, behaviors.ToolbarItemOptions{Tooltip: tool}).
						Key("tool-"+tool).Style(s.Width(48), s.Height(28)).OnClick(func() { activeTool.Set(tool) })
				}
				for _, col := range []string{"Red", "Blue"} {
					tb.RadioItem(col, func() bool { return swatch.Get() == col }, behaviors.ToolbarItemOptions{}).
						Key("swatch-"+col).Style(s.Width(20), s.Height(20)).OnClick(func() { swatch.Set(col) })
				}
			})
		})
	}

	tester := ui.NewTester(view, 640, 480)
	opts := uitest.AuditOptions{
		RequiredLabels:   []string{"Capture Mode", "Auto Save", "Tools", "Rect", "Arrow", "Red", "Blue"},
		RequireFocusable: true,
	}
	uitest.AssertAgentReady(t, tester, opts)
	uitest.AssertThemeParity(t, tester, opts)
	uitest.AssertDirectionParity(t, tester, opts)
}
