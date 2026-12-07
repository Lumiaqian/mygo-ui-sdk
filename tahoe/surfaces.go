package tahoe

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const panelCornerRadius = 26
const cardCornerRadius = 18

func ContentPanel(w *mygo.Window) ui.Element {
	palette := paletteReader()
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(WindowRadius(w, panelCornerRadius)),
		s.Background(func() s.Color { return ContentColor(palette().Dark) }),
		s.TextColor(func() s.Color { return palette().Text }))
}

func glassTintSpecForMode(level GlassLevel, dark bool) (s.Color, string) {
	switch level {
	case Clear:
		if dark {
			return s.Color{}, ""
		}
		return s.RGBA(248, 250, 255, .44), "rgba(248, 250, 255, 0.44)"
	case Frosted:
		if dark {
			return s.RGBA(18, 20, 28, .48), "rgba(18, 20, 28, 0.48)"
		}
		return s.RGBA(250, 252, 255, .68), "rgba(250, 252, 255, 0.68)"
	default:
		if dark {
			return s.RGBA(18, 20, 28, .18), "rgba(18, 20, 28, 0.18)"
		}
		return s.RGBA(248, 250, 255, .48), "rgba(248, 250, 255, 0.48)"
	}
}

func panelSurfaceWash(level GlassLevel, dark bool) s.Color {
	if dark {
		return s.Transparent
	}
	switch level {
	case Clear:
		return s.RGBA(255, 255, 255, .28)
	case Frosted:
		return s.RGBA(252, 253, 255, .48)
	default:
		return s.RGBA(250, 252, 255, .34)
	}
}

func glassStyle(level GlassLevel) glass.Style {
	if level == Clear {
		return glass.Clear
	}
	return glass.Regular
}

func Card(el ui.Element) ui.Element {
	palette := paletteReader()
	return el.Style(s.Radius(cardCornerRadius), s.BorderWidth(1), s.Dynamic(func() s.Attr {
		p := palette()
		return s.Of(s.Background(p.CardBg), s.BorderColor(p.CardBorder),
			s.Shadow(s.BoxShadow{Y: 1, Color: p.CardTopRim, Inset: true}))
	}))
}

func Hairline() {
	palette := paletteReader()
	ui.Box().Style(s.Height(1), s.Shrink(0), s.Background(func() s.Color { return palette().Divider }))
}

func GlassPanel(el ui.Element) ui.Element {
	palette := paletteReader()
	config := configReader()
	c := ui.Current()
	vibrancy := c.Vibrancy()
	return el.Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(panelCornerRadius), s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			p := palette()
			bg := s.Transparent
			switch {
			case c.Preferences().ReduceTransparency:
				bg = ContentColor(p.Dark)
			case vibrancy.Get():
				bg = panelSurfaceWash(config().GlassLevel, p.Dark)
			}
			return s.Of(s.Background(bg), s.BorderColor(p.PanelRim), s.TextColor(p.Text),
				s.Shadow(s.BoxShadow{Y: 1, Color: p.CardTopRim, Inset: true}))
		})).MaterialFunc(func() ui.Material {
		if c.Preferences().ReduceTransparency || vibrancy.Get() {
			return nil
		}
		level := config().GlassLevel
		clarity := float32(.30)
		switch level {
		case Clear:
			clarity = .78
		case Frosted:
			clarity = 0
		}
		tint, _ := glassTintSpecForMode(level, palette().Dark)
		return glass.Glass{Style: glassStyle(level), Clarity: clarity, Tint: tint}
	})
}

func FloatingCapsule(row ui.Element, radius float32, rim s.Color) ui.Element {
	palette := paletteReader()
	config := configReader()
	c := ui.Current()
	vibrancy := c.Vibrancy()
	return row.Style(s.Radius(radius), s.BorderWidth(1), s.BorderColor(rim),
		s.Dynamic(func() s.Attr {
			p := palette()
			level := config().GlassLevel
			bg := s.Transparent
			var shadows []s.BoxShadow
			switch {
			case c.Preferences().ReduceTransparency:
				bg = ContentColor(p.Dark)
			case vibrancy.Get():
				bg = panelSurfaceWash(level, p.Dark)
			default:
				alpha := float32(.14)
				if p.Dark {
					alpha = .34
				}
				shadows = append(shadows, s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(0, 0, 0, alpha)})
			}
			if !p.Dark && level == Clear && !c.Preferences().ReduceTransparency {
				shadows = append(shadows, s.BoxShadow{Y: 1, Color: s.RGBA(255, 255, 255, .65), Inset: true})
			}
			return s.Of(s.Background(bg), s.Shadow(shadows))
		})).MaterialFunc(func() ui.Material {
		if c.Preferences().ReduceTransparency || vibrancy.Get() {
			return nil
		}
		level := config().GlassLevel
		tint, _ := glassTintSpecForMode(level, palette().Dark)
		return glass.Glass{Style: glassStyle(level), Tint: tint}
	})
}

// GlassGroup lays out independent panes so adjacent glass cannot merge.
// Place controls that already provide their own chrome directly in the row.
func GlassGroup(radius, gap float32, fn func(add func(ui.Element) ui.Element)) {
	palette := paletteReader()
	config := configReader()
	c := ui.Current()
	vibrancy := c.Vibrancy()
	ui.Row().Style(s.Gap(gap), s.Align(s.Center)).Children(func() {
		fn(func(el ui.Element) ui.Element {
			return el.Style(s.Radius(radius)).MaterialFunc(func() ui.Material {
				if c.Preferences().ReduceTransparency || vibrancy.Get() {
					return nil
				}
				level, dark := config().GlassLevel, palette().Dark
				tint := s.RGBA(255, 255, 255, .16)
				if dark {
					tint = s.RGBA(20, 22, 30, .24)
				}
				if level == Frosted {
					tint, _ = glassTintSpecForMode(level, dark)
				}
				return glass.Glass{Style: glassStyle(level), Tint: tint}
			})
		})
	})
}

// MediaGlass styles an overlay on photographic or video content.
func MediaGlass(el ui.Element) ui.Element {
	prefs := ui.Current().Preferences
	white := s.RGB(255, 255, 255)
	return el.Style(s.TextColor(white), s.Dynamic(func() s.Attr {
		pr := prefs()
		var attrs []s.Attr
		if pr.ReduceTransparency {
			attrs = append(attrs, s.Background(s.RGB(32, 32, 36)))
		}
		if pr.HighContrast {
			attrs = append(attrs, s.BorderWidth(1), s.BorderColor(white))
		}
		return s.Of(attrs...)
	})).MaterialFunc(func() ui.Material {
		if prefs().ReduceTransparency {
			return nil
		}
		return glass.Glass{Style: glass.Clear, Tint: s.RGBA(0, 0, 0, .35)}
	})
}

func MediaPill(label string) ui.Element {
	return MediaGlass(ui.Row().Style(s.Radius(999), s.Padding(3, 9), s.AlignSelf(s.Start))).Children(func() {
		ui.Text(label).Style(s.FontSize(textSize(12)), s.FontWeight(600), s.NoWrap(true))
	})
}
