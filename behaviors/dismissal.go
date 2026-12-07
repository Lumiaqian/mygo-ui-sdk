package behaviors

import "github.com/egoist/mygo/ui"

// DismissReason identifies what triggered dismissal of a surface.
type DismissReason uint8

const (
	DismissNone DismissReason = iota
	DismissEscape
	DismissOutsidePress
)

// DismissOptions configures light-dismiss behavior for custom overlays.
type DismissOptions struct {
	DisableEscape           bool
	DisableOutsidePress     bool
	IgnoreEscapeWhileTyping bool
}

// OnDismiss registers light-dismiss handlers for the lifetime of the
// mounted surface. Mount the surface only while it is open.
func OnDismiss(surface ui.Element, opts DismissOptions, close func(DismissReason)) {
	if close == nil {
		return
	}
	if !opts.DisableEscape {
		c := ui.Current()
		ui.Shortcut(0, ui.KeyEscape, func() {
			if surface.Valid() && (!opts.IgnoreEscapeWhileTyping || !c.FocusTakesText()) {
				close(DismissEscape)
			}
		})
	}
	if !opts.DisableOutsidePress {
		surface.OnPressOutside(func() { close(DismissOutsidePress) })
	}
}
