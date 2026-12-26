package tahoe_test

import (
	"testing"

	"github.com/Lumiaqian/mygo-ui-sdk/tahoe"
	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGroupedListKeepsRowActions(t *testing.T) {
	presses := 0
	v := ui.NewTester(func() {
		tahoe.GroupedList(tahoe.GroupedListOptions{Title: "Settings", DividerStart: 48, DividerEnd: 18, Footer: "Local", Surface: s.Radius(25)}, nil, func() {
			ui.Button("Open").OnClick(func() { presses++ })
			ui.Text("Description")
		}, nil, func() { ui.Button("Next") })
	}, 360, 280)
	opts := uitest.AuditOptions{RequiredLabels: []string{"Settings", "Open", "Next"}, RequireFocusable: true}
	uitest.AssertDirectionParity(t, v, opts)
	uitest.AssertThemeParity(t, v, opts)
	if err := v.Click("Open"); err != nil || presses != 1 {
		t.Fatal("row action", err, presses)
	}
}

func TestGroupedListDividerTracksDirection(t *testing.T) {
	tt := ui.NewTester(func() {
		row := func() { ui.Box().Style(s.Height(24)) }
		tahoe.GroupedList(tahoe.GroupedListOptions{
			DividerStart: 48, DividerEnd: 12, Surface: s.Background(s.RGB(255, 255, 255)),
		}, nil, row, nil, row)
	}, 200, 80)
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt.SetDirection(dir)
		tt.Frame()
		img := tt.Image()
		left, right := 24, 176
		if dir == ui.RightToLeft {
			left, right = right, left
		}
		fill, line := img.RGBAAt(100, 23), img.RGBAAt(100, 24)
		if fill == line || img.RGBAAt(left, 24) != fill || img.RGBAAt(right, 24) != line || img.RGBAAt(100, 25) != fill {
			t.Fatalf("expected one inset divider in direction %v", dir)
		}
	}
}

func TestSwitchWithContentKeepsSingleAction(t *testing.T) {
	on := ui.NewSignal(false)
	changes := 0
	v := ui.NewTester(func() {
		tahoe.SwitchWithContent("sync", on, "Sync", func() {
			ui.Text("10 min")
		}).OnChange(func() { changes++ })
	}, 320, 100)
	opts := uitest.AuditOptions{RequiredLabels: []string{"Sync"}, RequireFocusable: true}
	uitest.AssertDirectionParity(t, v, opts)
	uitest.AssertThemeParity(t, v, opts)
	if err := v.Click("Sync"); err != nil || !on.Peek() || changes != 1 {
		t.Fatal("custom switch", err, on.Peek(), changes)
	}
	if err := v.Focus("Sync"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, ui.KeySpace)
	if on.Peek() || changes != 2 {
		t.Fatal("Space must toggle the whole row exactly once")
	}
}
