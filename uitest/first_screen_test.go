package uitest_test

import (
	"strings"
	"testing"

	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheckFirstScreen(t *testing.T) {
	render := func(height int) *ui.Tester {
		return ui.NewTester(func() {
			ui.Column().Children(func() {
				ui.Box().Style(s.Width(80), s.Height(40), s.Shrink(0))
				ui.ButtonBase().Key("save").Label("Save").Style(s.Width(80), s.Height(32), s.Shrink(0))
			})
		}, 120, float32(height))
	}
	full := render(140)
	for _, tc := range []struct {
		name           string
		height         int
		label, problem string
	}{
		{"visible", 100, "Save", ""},
		{"partial", 55, "Save", "bounds"},
		{"offscreen", 25, "Save", "offscreen"},
		{"missing", 100, "Other", "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := uitest.CheckFirstScreen(render(tc.height), full, ui.Rect{W: 120, H: float32(tc.height)}, ui.RoleButton, tc.label)
			if tc.problem == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.problem) {
				t.Fatalf("expected %s, got %v", tc.problem, err)
			}
		})
	}
}
