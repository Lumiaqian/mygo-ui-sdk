package main

import (
	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
	"github.com/egoist/mygo/ui"
	"os"
	"testing"
)

func TestLibrary(t *testing.T) {
	s := library{name: "Personal library", sync: true}
	tester := ui.NewTester(s.view, 420, 320)
	opts := uitest.AuditOptions{RequiredLabels: []string{"Library name", "Save preferences", "Sync across devices", "Layout"}, RequireFocusable: true}
	uitest.AssertAgentReady(t, tester, opts)
	uitest.AssertThemeParity(t, tester, opts)
	uitest.AssertDirectionParity(t, tester, opts)
	full := ui.NewTester(s.view, 420, 640)
	if err := uitest.CheckFirstScreen(tester, full, ui.Rect{W: 420, H: 320}, ui.RoleButton, "Save preferences"); err != nil {
		t.Fatal(err)
	}
	dir := os.Getenv("TAHOE_SNAPSHOTS")
	for _, reduced := range []bool{false, true} {
		stem := "library"
		if reduced {
			stem += "-opaque"
		}
		tester.SetPreferences(ui.Preferences{ReduceTransparency: reduced, HighContrast: reduced})
		if err := uitest.SaveThemeSnapshots(tester, dir, stem, false); err != nil {
			t.Fatal(err)
		}
	}
}
