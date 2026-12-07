package tahoe

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func ConcentricRadius(outer, inset, minR float32) float32 { return max(minR, outer-inset) }
func WindowRadius(w *mygo.Window, fallback float32) float32 {
	radius := fallback
	if w != nil {
		if r := float32(w.CornerRadius()); r > 0 {
			radius = r
		}
	}
	return radius
}

// TextSize scales an explicit metric by the current accessibility setting.
func TextSize(size float32) float32 {
	return scaleText(size, ui.Untrack(ui.Current().Preferences).TextScale)
}

// Capture the window so the binding can also run while it is being resized.
func textSize(size float32) func() float32 {
	prefs := ui.Current().Preferences
	return func() float32 { return scaleText(size, prefs().TextScale) }
}

func scaleText(size, scale float32) float32 {
	if scale <= 0 {
		return size
	}
	return size * scale
}
