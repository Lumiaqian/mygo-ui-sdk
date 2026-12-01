package tahoe

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestThemeIsolation(t *testing.T) {
	for _, cfg := range []Config{{Appearance: Light, Accent: ui.RGB(120, 20, 20)}, {Appearance: Dark, Accent: ui.RGB(20, 90, 70)}} {
		t.Run(string(cfg.Appearance), func(t *testing.T) {
			view := func(c *ui.Context) {
				WithTheme(c, cfg, func() {
					WithTheme(c, Config{GlassLevel: Clear}, func() {
						if CurrentConfig(c).GlassLevel != Clear {
							t.Fatal("inner theme missing")
						}
					})
					if p := CurrentPalette(c); CurrentConfig(c) != cfg || p.Dark != (cfg.Appearance == Dark) || p.Accent != cfg.Accent {
						t.Fatalf("outer palette %+v", p)
					}
				})
				if CurrentConfig(c) != (Config{}) {
					t.Fatal("scope leaked")
				}
			}
			// MyGo v0.10.0 initializes process-wide frame statistics in NewTester.
			// Construct sequentially, then exercise independent windows concurrently.
			x := ui.NewTester(view, 100, 100)
			t.Parallel()
			for range 12 {
				x.Frame()
			}
		})
	}
}
func TestPreferencesAndHeader(t *testing.T) {
	var palette Palette
	var size float32
	var state PanelEnterState
	x := ui.NewTester(func(c *ui.Context) {
		palette = CurrentPalette(c)
		size = TextSize(c, 10)
		PanelEnter(c, ui.Column(c), &state).Children(func() { PanelHeader(c, nil, "Library", nil) })
	}, 300, 120)
	state = PanelEnterState{}
	x.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true, ReduceTransparency: true, TextScale: 1.5})
	x.SetTitleBar(ui.TitleBar{Left: 84, Height: 52})
	x.Frame()
	if size != 15 || palette.TextMuted != palette.Text || palette.CardBg.A != 255 || state.started {
		t.Fatal(size, palette, state)
	}
	if n, ok := x.AccessByRole(ui.RoleText, "Library"); !ok || n.Bounds.X < 84 {
		t.Fatalf("title %+v", n)
	}
	if ConcentricRadius(26, 8, 4) != 18 || ConcentricRadius(5, 10, 2) != 2 {
		t.Fatal("concentric radius")
	}
}

func TestIconFallback(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`))
	tester := ui.NewTester(func(c *ui.Context) { Icon(c, "nonexistent.tahoe.test.symbol", svg, 20, ui.RGB(243, 17, 41)) }, 40, 40)
	img := tester.Image()
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if p.R == 243 && p.G == 17 && p.B == 41 {
				return
			}
		}
	}
	t.Fatal("fallback SVG did not paint")
}

func iconPixels(cfg Config, name string, svg *ui.SVG) []byte {
	tester := ui.NewTester(func(c *ui.Context) { WithTheme(c, cfg, func() { Icon(c, name, svg, 20, ui.RGB(243, 17, 41)) }) }, 40, 40)
	return tester.Image().Pix
}
func TestSVGOnly(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`))
	got := iconPixels(Config{SVGOnly: true}, "xmark", svg)
	missing := iconPixels(Config{}, "nonexistent.tahoe.test.symbol", svg)
	if !bytes.Equal(got, missing) {
		t.Fatal("SVG-only mode did not paint the fallback")
	}
	if bytes.Equal(got, iconPixels(Config{SVGOnly: true}, "xmark", nil)) {
		t.Fatal("SVG-only mode with no artwork should leave its box empty")
	}
}
