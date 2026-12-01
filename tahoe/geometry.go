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
func TextSize(c *ui.Context, size float32) float32 {
	scale := c.Preferences().TextScale
	if scale <= 0 {
		return size
	}
	return size * scale
}
