package uitest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
)

func TestViewportComparison(t *testing.T) {
	a := image.NewRGBA(image.Rect(2, 4, 4, 5))
	b := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	b.Set(0, 0, color.White)
	a.Set(3, 4, color.RGBA{R: 243, G: 255, B: 255, A: 255})
	d, err := uitest.Compare(a, b, 11)
	if err != nil || d.Pixels != 2 || d.Changed != 1 || d.Mean != 2 {
		t.Fatal(d, err)
	}
	if d, err = uitest.Compare(a, b, 12); err != nil || d.Changed != 0 {
		t.Fatal(d, err)
	}
	if _, err = uitest.Compare(a, b.SubImage(image.Rect(0, 0, 1, 1)), 0); err == nil {
		t.Fatal("incompatible viewport accepted")
	}
}
