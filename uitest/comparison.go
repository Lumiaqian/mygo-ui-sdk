package uitest

import (
	"errors"
	"image"
	"image/color"
)

// Difference reports absolute per-channel errors in a shared viewport.
// Transparency is composited over white before comparison.
type Difference struct {
	Changed, Pixels int
	Mean            float64
}

// Compare checks screenshots of equal size, without rescaling or aligning
// them. A pixel counts as changed if any channel exceeds tolerance.
func Compare(reference, actual image.Image, tolerance uint8) (Difference, error) {
	var d Difference
	if reference == nil || actual == nil || reference.Bounds().Empty() || reference.Bounds().Size() != actual.Bounds().Size() {
		return d, errors.New("comparison requires two non-empty images of equal size")
	}
	a0, b0 := reference.Bounds().Min, actual.Bounds().Min
	size := reference.Bounds().Size()
	d.Pixels = size.X * size.Y
	var sum uint64
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			a := whiteRGB(reference.At(a0.X+x, a0.Y+y))
			b := whiteRGB(actual.At(b0.X+x, b0.Y+y))
			var peak int
			for i := range a {
				delta := max(a[i], b[i]) - min(a[i], b[i])
				peak = max(peak, delta)
				sum += uint64(delta)
			}
			if peak > int(tolerance) {
				d.Changed++
			}
		}
	}
	d.Mean = float64(sum) / (3 * float64(d.Pixels))
	return d, nil
}

func whiteRGB(c color.Color) [3]int {
	r, g, b, a := c.RGBA()
	bg := 0xffff - a
	return [3]int{int((r + bg) >> 8), int((g + bg) >> 8), int((b + bg) >> 8)}
}
