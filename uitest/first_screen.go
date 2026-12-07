package uitest

import (
	"fmt"
	"github.com/egoist/mygo/ui"
)

// CheckFirstScreen checks named controls of one role in two settled frames of
// the same view. Render full at the same width with enough height to expose
// the complete controls. Use for targets anchored to the top of the view.
func CheckFirstScreen(viewport, full *ui.Tester, area ui.Rect, role ui.AccessRole, names ...string) error {
	for _, name := range names {
		if name == "" {
			return fmt.Errorf("first screen: missing control name")
		}
		got, ok := viewport.AccessByRole(role, name)
		want, found := full.AccessByRole(role, name)
		if !ok || !found {
			return fmt.Errorf("%q: target missing (viewport present=%t, reference present=%t)", name, ok, found)
		}
		if got.Offscreen || want.Offscreen {
			return fmt.Errorf("%q: offscreen (viewport=%t, reference=%t)", name, got.Offscreen, want.Offscreen)
		}
		if got.Disabled || !got.Focusable {
			return fmt.Errorf("%q: disabled=%t focusable=%t", name, got.Disabled, got.Focusable)
		}
		b := got.Bounds
		if b.W <= 0 || b.H <= 0 || b != want.Bounds || b.X < area.X || b.Y < area.Y || b.X+b.W > area.X+area.W || b.Y+b.H > area.Y+area.H {
			return fmt.Errorf("%q: visible bounds %+v, reference bounds %+v, viewport %+v", name, b, want.Bounds, area)
		}
	}
	return nil
}
