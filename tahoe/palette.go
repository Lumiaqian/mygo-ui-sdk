package tahoe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Palette struct {
	Dark           bool
	Text           s.Color
	TextSecondary  s.Color
	TextMuted      s.Color
	Accent         s.Color
	AccentText     s.Color
	PanelRim       s.Color
	CardBg         s.Color
	CardBgHover    s.Color
	CardBorder     s.Color
	CardTopRim     s.Color
	ActiveBg       s.Color
	ActiveBorder   s.Color
	ActiveText     s.Color
	InputBg        s.Color
	InputBorder    s.Color
	Divider        s.Color
	SubtleBtnBg    s.Color
	SubtleBtnHover s.Color
	SubtleBorder   s.Color
	BadgeSuccessBg s.Color
	BadgeSuccessBd s.Color
	BadgeSuccessFg s.Color
	BadgeInfoBg    s.Color
	BadgeInfoBd    s.Color
	BadgeInfoFg    s.Color
}

func ContentColor(dark bool) s.Color {
	if dark {
		return s.RGB(32, 34, 39)
	}
	return s.RGB(245, 246, 248)
}

// CurrentPalette returns the palette for the current view scope.
func CurrentPalette() Palette {
	return ui.Untrack(paletteReader())
}

func PaletteOf(cfg Config) Palette {
	c := ui.Current()
	return ui.Untrack(func() Palette { return paletteOf(c.Theme(), c.Preferences(), cfg) })
}

func themeReader() func() *ui.Theme {
	if scope := currentScope(); scope != nil {
		return scope.theme.Get
	}
	return ui.Current().Theme
}

func paletteReader() func() Palette {
	c := ui.Current()
	if scope := currentScope(); scope != nil {
		return func() Palette { return paletteOf(scope.theme.Get(), c.Preferences(), scope.config()) }
	}
	return func() Palette { return paletteOf(c.Theme(), c.Preferences(), Config{}) }
}

func paletteOf(theme *ui.Theme, prefs ui.Preferences, cfg Config) Palette {
	p := basePalette(theme, cfg)
	if prefs.ReduceTransparency {
		base := ContentColor(p.Dark)
		for _, v := range []*s.Color{&p.CardBg, &p.CardBgHover, &p.InputBg, &p.ActiveBg, &p.SubtleBtnBg, &p.SubtleBtnHover} {
			*v = base.Mix(s.RGB(v.R, v.G, v.B), float32(v.A)/255)
		}
	}
	if prefs.HighContrast {
		p.TextMuted = p.Text
		p.TextSecondary = p.Text
		edge := p.Text.Alpha(0.65)
		p.Divider = edge
		p.CardBorder = edge
		p.SubtleBorder = edge
		p.InputBorder = edge
		p.PanelRim = edge
	}
	return p
}
func basePalette(theme *ui.Theme, cfg Config) Palette {
	dark := theme.Dark
	switch cfg.Appearance {
	case Dark:
		dark = true
	case Light:
		dark = false
	}
	accent := theme.Resolve(theme.Accent)
	if cfg.Accent.A != 0 {
		accent = cfg.Accent
	}

	white := s.RGB(255, 255, 255)
	black := s.RGB(0, 0, 0)

	if dark {
		cardBg := s.RGBA(255, 255, 255, 0.065)
		cardBgHover := s.RGBA(255, 255, 255, 0.11)
		cardBorder := s.RGBA(255, 255, 255, 0.10)
		inputBg := s.RGBA(0, 0, 0, 0.22)
		return Palette{
			Dark:           true,
			Text:           s.RGBA(246, 248, 252, 0.95),
			TextSecondary:  s.RGBA(224, 228, 238, 0.76),
			TextMuted:      s.RGBA(198, 206, 220, 0.54),
			Accent:         accent,
			AccentText:     white,
			PanelRim:       s.RGBA(255, 255, 255, 0.11),
			CardBg:         cardBg,
			CardBgHover:    cardBgHover,
			CardBorder:     cardBorder,
			CardTopRim:     s.RGBA(255, 255, 255, 0.10),
			ActiveBg:       accent.Alpha(0.30),
			ActiveBorder:   accent.Mix(white, 0.34).Alpha(0.72),
			ActiveText:     accent.Mix(white, 0.72),
			InputBg:        inputBg,
			InputBorder:    s.RGBA(255, 255, 255, 0.10),
			Divider:        s.RGBA(255, 255, 255, 0.08),
			SubtleBtnBg:    s.RGBA(255, 255, 255, 0.07),
			SubtleBtnHover: s.RGBA(255, 255, 255, 0.13),
			SubtleBorder:   s.RGBA(255, 255, 255, 0.13),
			BadgeSuccessBg: s.RGBA(48, 209, 88, 0.14),
			BadgeSuccessBd: s.RGBA(48, 209, 88, 0.24),
			BadgeSuccessFg: s.RGB(122, 242, 166),
			BadgeInfoBg:    accent.Alpha(0.16),
			BadgeInfoBd:    accent.Mix(white, 0.32).Alpha(0.32),
			BadgeInfoFg:    accent.Mix(white, 0.48),
		}
	}

	cardBg := s.RGBA(255, 255, 255, 0.64)
	cardBgHover := s.RGBA(255, 255, 255, 0.82)
	cardBorder := s.RGBA(0, 0, 0, 0.065)
	inputBg := s.RGBA(0, 0, 0, 0.055)
	return Palette{
		Dark:           false,
		Text:           s.RGBA(18, 20, 26, 0.94),
		TextSecondary:  s.RGBA(34, 38, 48, 0.76),
		TextMuted:      s.RGBA(54, 60, 72, 0.60),
		Accent:         accent,
		AccentText:     white,
		PanelRim:       s.RGBA(255, 255, 255, 0.65),
		CardBg:         cardBg,
		CardBgHover:    cardBgHover,
		CardBorder:     cardBorder,
		CardTopRim:     s.RGBA(255, 255, 255, 0.78),
		ActiveBg:       accent.Alpha(0.16),
		ActiveBorder:   accent.Alpha(0.68),
		ActiveText:     accent.Mix(black, 0.18),
		InputBg:        inputBg,
		InputBorder:    s.RGBA(0, 0, 0, 0.11),
		Divider:        s.RGBA(0, 0, 0, 0.09),
		SubtleBtnBg:    s.RGBA(0, 0, 0, 0.055),
		SubtleBtnHover: s.RGBA(0, 0, 0, 0.095),
		SubtleBorder:   s.RGBA(0, 0, 0, 0.09),
		BadgeSuccessBg: s.RGBA(34, 197, 94, 0.15),
		BadgeSuccessBd: s.RGBA(22, 163, 74, 0.30),
		BadgeSuccessFg: s.RGB(18, 124, 62),
		BadgeInfoBg:    accent.Alpha(0.14),
		BadgeInfoBd:    accent.Alpha(0.28),
		BadgeInfoFg:    accent.Mix(black, 0.22),
	}
}
