package uitest_test

import (
	"testing"

	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheckNoClip(t *testing.T) {
	var text ui.Reader[bool]
	view := func() {
		ui.Button("Clipped horizontally").Style(s.Position(s.Absolute), s.Left(96), s.Top(0), s.Width(150))
		ui.Button("Clipped vertically").Style(s.Position(s.Absolute), s.Left(0), s.Top(62), s.Width(110), s.Height(50))
		ui.Button("Fully hidden").Style(s.Position(s.Absolute), s.Left(140), s.Top(124), s.Width(78))
		text = ui.Text("Probe for ellipsis").Style(s.Position(s.Absolute), s.Left(0), s.Top(35),
			s.Width(37), s.SingleLine(true), s.Ellipsis("…")).Truncated()
	}
	tt := ui.NewTester(view, 140, 80)
	opts := uitest.ClipOptions{Viewport: ui.Size{Width: 140, Height: 80},
		Text: []uitest.ClipProbe{{Target: uitest.ClipTarget{Role: ui.RoleText, Name: "Probe for ellipsis"}, Truncated: text}}}
	findings := uitest.CheckNoClip(tt, nil, opts)
	want := map[string]uitest.ClipKind{"Clipped horizontally": uitest.ClipShrunk,
		"Clipped vertically": uitest.ClipShrunk, "Fully hidden": uitest.ClipHidden, "Probe for ellipsis": uitest.ClipTruncated}
	for _, f := range findings {
		t.Logf("RED %s", f)
		if want[f.Target.Name] != f.Kind {
			t.Errorf("unexpected finding %v", f)
		}
		delete(want, f.Target.Name)
	}
	if len(want) != 0 {
		t.Fatalf("missing clipping findings %v", want)
	}
	if got, _ := tt.AccessNamed("Clipped horizontally"); got.Bounds.W != 44 {
		t.Fatalf("not restored to viewport: %+v", got.Bounds)
	}
	opts.AllowTruncation = []uitest.ClipTarget{opts.Text[0].Target}
	opts.IgnoreClip = []uitest.ClipTarget{{Role: ui.RoleButton, Name: "Clipped horizontally"},
		{Role: ui.RoleButton, Name: "Clipped vertically"}, {Role: ui.RoleButton, Name: "Fully hidden"}}
	uitest.AssertNoClip(t, tt, nil, opts)
}

func TestResponsiveResizeIsNotClipping(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Button("Responsive").Style(s.Width(s.Fill), s.Height(22))
	}, 200, 100)
	uitest.AssertNoClip(t, tt, nil, uitest.ClipOptions{Viewport: ui.Size{Width: 200, Height: 100}})
}

func TestCheckNoClipMatchesRepeatedNamesAroundHiddenSibling(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Button("Repeat").Style(s.Width(40))
		ui.Button("Repeat").AccessHidden(true).Style(s.Position(s.Absolute), s.Left(70), s.Width(110))
		ui.Text("Repeat").Style(s.Position(s.Absolute), s.Left(35), s.Top(62))
		ui.Button("Repeat").Style(s.Position(s.Absolute), s.Left(100), s.Top(34), s.Width(100))
	}, 140, 90)
	findings := uitest.CheckNoClip(tt, nil, uitest.ClipOptions{})
	target := uitest.ClipTarget{Role: ui.RoleButton, Name: "Repeat", Occurrence: 1}
	if len(findings) != 1 || findings[0].Target != target || findings[0].Kind != uitest.ClipShrunk ||
		findings[0].Visible.W != 40 || findings[0].Wanted.W != 100 {
		t.Fatalf("expected only the second accessible button to be clipped: %+v", findings)
	}
}
