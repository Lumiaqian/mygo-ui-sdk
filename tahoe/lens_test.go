package tahoe

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReducedMotionLensFrames(t *testing.T) {
	var target, x, swell float32
	pressed := false
	tester := ui.NewTester(func(c *ui.Context) {
		x, swell = lensMotion(c, ui.Box(c.Key("lens")), target, false, pressed)
	}, 120, 50)
	tester.SetPreferences(ui.Preferences{ReduceMotion: true})
	for _, elapsed := range []time.Duration{0, 16 * time.Millisecond, time.Second} {
		target = 38
		pressed = true
		tester.Advance(elapsed)
		tester.Frame()
		if x != target || swell != 0 {
			t.Fatalf("at %v: x=%v swell=%v", elapsed, x, swell)
		}
	}
}

func TestSegmentLargeLabelAndDrag(t *testing.T) {
	for _, control := range []func(*ui.Context, string, int, []string) int{Segmented, CompactSegmented} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			selected := 0
			tester := ui.NewTester(func(c *ui.Context) {
				if n := control(c, "Playback", selected, []string{"循环", "播完一遍"}); n >= 0 {
					selected = n
				}
			}, 400, 100)
			tester.SetDirection(direction)
			tester.SetPreferences(ui.Preferences{TextScale: 1.5})
			tester.Frame()
			a, ok := tester.Find("循环")
			b, found := tester.Find("播完一遍")
			if !ok || !found || (b.X < a.X+a.W && a.X < b.X+b.W) || b.W < 4*11*1.5+18 || b.X+b.W > 400 {
				t.Fatalf("label bounds %v %v", a, b)
			}
			x, y := a.X+a.W/2, a.Y+a.H/2
			end := b.X + b.W/2
			tester.Press(x, y)
			tester.Move(end, y)
			tester.Release(end, y)
			tester.Frame()
			if selected != 1 {
				t.Fatal("drag did not select the second segment")
			}
		}
	}
}
