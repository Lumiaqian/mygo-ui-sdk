package tahoe

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemeIsolation(t *testing.T) {
	for _, cfg := range []Config{{Appearance: Light, Accent: s.RGB(120, 20, 20)}, {Appearance: Dark, Accent: s.RGB(20, 90, 70)}} {
		t.Run(string(cfg.Appearance), func(t *testing.T) {
			t.Parallel()
			ui.TakeTurn(t)
			show := ui.NewSignal(false)
			view := func() {
				WithTheme(cfg, func() {
					WithTheme(Config{GlassLevel: Clear}, func() {
						ui.Show(show, func() {
							if CurrentConfig().GlassLevel != Clear || CurrentPalette().Accent != cfg.Accent {
								t.Fatal("retained branch lost the nested theme")
							}
						})
					})
					if p := CurrentPalette(); CurrentConfig() != cfg || p.Dark != (cfg.Appearance == Dark) || p.Accent != cfg.Accent {
						t.Fatalf("outer palette %+v", p)
					}
				})
				if CurrentConfig() != (Config{}) {
					t.Fatal("scope leaked")
				}
			}
			x := ui.NewTester(view, 100, 100)
			x.SetDark(cfg.Appearance != Dark)
			show.Set(true)
			x.Frame()
		})
	}
}

func TestWithThemeFuncUpdatesMountedGlassAndReleasesScope(t *testing.T) {
	t.Parallel()
	ui.TakeTurn(t)
	cfg := ui.NewSignal(Config{Appearance: Light})
	mounted := ui.NewSignal(true)
	var nodes [3]ui.Element
	var readPalette func() Palette
	var readTheme func() *ui.Theme
	builds := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(45, 75, 105))).Children(func() {
			ui.Show(mounted, func() {
				WithThemeFunc(cfg.Get, func() {
					builds++
					readPalette, readTheme = paletteReader(), themeReader()
					nodes[0] = GlassPanel(ui.Box()).Style(s.Width(160), s.Height(64))
					nodes[1] = FloatingCapsule(ui.Row().Style(s.Align(s.Center), s.Justify(s.Center)), 14, s.Transparent).
						Style(s.Width(160), s.Height(42)).Children(func() { ui.Text("Floating controls") })
					GlassGroup(14, 10, func(add func(ui.Element) ui.Element) {
						nodes[2] = add(ui.Box()).Style(s.Width(160), s.Height(42))
					})
				})
			})
		})
	}, 180, 160)
	sample := func() [3]color.RGBA {
		tt.Frame()
		frame := tt.Image()
		var colors [3]color.RGBA
		for i, node := range nodes {
			b := node.Bounds()
			colors[i] = frame.RGBAAt(int(b.X+b.W*.15), int(b.Y+b.H/2))
		}
		return colors
	}
	regular := sample()
	firstTheme := ui.Untrack(readTheme)
	cfg.Set(Config{Appearance: Light, GlassLevel: Clear})
	clear := sample()
	saveEvidence(t, tt, "light-clear-capsule-on-dark")
	if ui.Untrack(readTheme) != firstTheme {
		t.Fatal("glass-only changes replaced the scoped UI theme")
	}
	cfg.Set(Config{Appearance: Light, GlassLevel: Frosted})
	frosted := sample()
	for i := range nodes {
		if regular[i] == clear[i] || clear[i] == frosted[i] || regular[i] == frosted[i] {
			t.Errorf("glass pane %d did not show three modes: regular=%v clear=%v frosted=%v", i, regular[i], clear[i], frosted[i])
		}
	}

	accent := s.RGB(154, 67, 183)
	cfg.Set(Config{Appearance: Dark, GlassLevel: Frosted, Accent: accent})
	tt.Frame()
	lastTheme := ui.Untrack(readTheme)
	if p := ui.Untrack(readPalette); !p.Dark || p.Accent != accent || lastTheme == firstTheme || builds != 1 {
		t.Fatalf("theme change did not reach the mounted subtree: dark=%t accent=%v builds=%d", p.Dark, p.Accent, builds)
	}
	if _, exists := themeScopes.Load(firstTheme); exists {
		t.Error("old theme association survived replacement")
	}
	mounted.Set(false)
	tt.Frame()
	if _, exists := themeScopes.Load(lastTheme); exists {
		t.Error("theme association survived unmount")
	}
}

func TestPreferencesAndHeader(t *testing.T) {
	var palette Palette
	var size float32
	x := ui.NewTester(func() {
		read, scale := paletteReader(), textSize(10)
		ui.Effect(func() { palette, size = read(), scale() })
		PanelEnter(ui.Column()).Children(func() { PanelHeader(nil, "Library", nil) })
	}, 300, 120)
	x.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true, ReduceTransparency: true, TextScale: 1.5})
	x.SetTitleBar(ui.TitleBar{Left: 84, Height: 52})
	x.Advance(time.Second)
	x.Frame()
	if size != 15 || palette.TextMuted != palette.Text || palette.CardBg.A != 255 {
		t.Fatal(size, palette)
	}
	if n, ok := x.AccessByRole(ui.RoleText, "Library"); !ok || n.Bounds.X < 84 ||
		n.Bounds.X+n.Bounds.W/2 < 149 || n.Bounds.X+n.Bounds.W/2 > 151 {
		t.Fatalf("title %+v", n)
	}
	if ConcentricRadius(26, 8, 4) != 18 || ConcentricRadius(5, 10, 2) != 2 {
		t.Fatal("concentric radius")
	}
}

func TestIconFallback(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`))
	tester := ui.NewTester(func() { Icon("nonexistent.tahoe.test.symbol", svg, 20, s.RGB(243, 17, 41)) }, 40, 40)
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
	tester := ui.NewTester(func() { WithTheme(cfg, func() { Icon(name, svg, 20, s.RGB(243, 17, 41)) }) }, 40, 40)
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
