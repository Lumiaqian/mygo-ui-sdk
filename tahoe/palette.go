package tahoe

import (
	"github.com/egoist/mygo/ui"
)

type Palette struct {
	Dark           bool
	Text           ui.Color
	TextSecondary  ui.Color
	TextMuted      ui.Color
	Accent         ui.Color
	AccentText     ui.Color
	PanelRim       ui.Color
	CardBg         ui.Color
	CardBgHover    ui.Color
	CardBorder     ui.Color
	CardTopRim     ui.Color
	ActiveBg       ui.Color
	ActiveBorder   ui.Color
	ActiveText     ui.Color
	InputBg        ui.Color
	InputBorder    ui.Color
	Divider        ui.Color
	SubtleBtnBg    ui.Color
	SubtleBtnHover ui.Color
	SubtleBorder   ui.Color
	BadgeSuccessBg ui.Color
	BadgeSuccessBd ui.Color
	BadgeSuccessFg ui.Color
	BadgeInfoBg    ui.Color
	BadgeInfoBd    ui.Color
	BadgeInfoFg    ui.Color
}

func ContentColor(dark bool) ui.Color {
	if dark {
		return ui.RGB(32, 34, 39)
	}
	return ui.RGB(245, 246, 248)
}
func CurrentPalette(c *ui.Context) Palette {
	return PaletteOf(c, CurrentConfig(c))
}
func PaletteOf(c *ui.Context, cfg Config) Palette {
	p := basePalette(c, cfg)
	prefs := c.Preferences()
	if prefs.ReduceTransparency {
		base := ContentColor(p.Dark)
		for _, v := range []*ui.Color{&p.CardBg, &p.CardBgHover, &p.InputBg, &p.ActiveBg, &p.SubtleBtnBg, &p.SubtleBtnHover} {
			*v = base.Mix(ui.RGB(v.R, v.G, v.B), float32(v.A)/255)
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
func basePalette(c *ui.Context, cfg Config) Palette {
	t := c.Theme()

	dark := t.Dark
	switch cfg.Appearance {
	case "dark":
		dark = true
	case "light":
		dark = false
	}

	accent := t.Accent
	if cfg.Accent.A != 0 {
		accent = cfg.Accent
	}
	if accent.A == 0 {
		if dark {
			accent = ui.RGB(10, 132, 255)
		} else {
			accent = ui.RGB(0, 122, 255)
		}
	}

	white := ui.RGB(255, 255, 255)
	black := ui.RGB(0, 0, 0)

	if dark {
		cardBg := ui.RGBA(255, 255, 255, 0.065)
		cardBgHover := ui.RGBA(255, 255, 255, 0.11)
		cardBorder := ui.RGBA(255, 255, 255, 0.10)
		inputBg := ui.RGBA(0, 0, 0, 0.22)
		return Palette{
			Dark:           true,
			Text:           ui.RGBA(246, 248, 252, 0.95),
			TextSecondary:  ui.RGBA(224, 228, 238, 0.76),
			TextMuted:      ui.RGBA(198, 206, 220, 0.54),
			Accent:         accent,
			AccentText:     white,
			PanelRim:       ui.RGBA(255, 255, 255, 0.11),
			CardBg:         cardBg,
			CardBgHover:    cardBgHover,
			CardBorder:     cardBorder,
			CardTopRim:     ui.RGBA(255, 255, 255, 0.10),
			ActiveBg:       accent.Alpha(0.30),
			ActiveBorder:   accent.Mix(white, 0.34).Alpha(0.72),
			ActiveText:     accent.Mix(white, 0.72),
			InputBg:        inputBg,
			InputBorder:    ui.RGBA(255, 255, 255, 0.10),
			Divider:        ui.RGBA(255, 255, 255, 0.08),
			SubtleBtnBg:    ui.RGBA(255, 255, 255, 0.07),
			SubtleBtnHover: ui.RGBA(255, 255, 255, 0.13),
			SubtleBorder:   ui.RGBA(255, 255, 255, 0.13),
			BadgeSuccessBg: ui.RGBA(48, 209, 88, 0.14),
			BadgeSuccessBd: ui.RGBA(48, 209, 88, 0.24),
			BadgeSuccessFg: ui.RGB(122, 242, 166),
			BadgeInfoBg:    accent.Alpha(0.16),
			BadgeInfoBd:    accent.Mix(white, 0.32).Alpha(0.32),
			BadgeInfoFg:    accent.Mix(white, 0.48),
		}
	}

	cardBg := ui.RGBA(255, 255, 255, 0.64)
	cardBgHover := ui.RGBA(255, 255, 255, 0.82)
	cardBorder := ui.RGBA(0, 0, 0, 0.065)
	inputBg := ui.RGBA(0, 0, 0, 0.055)
	return Palette{
		Dark:           false,
		Text:           ui.RGBA(18, 20, 26, 0.94),
		TextSecondary:  ui.RGBA(34, 38, 48, 0.76),
		TextMuted:      ui.RGBA(54, 60, 72, 0.60),
		Accent:         accent,
		AccentText:     white,
		PanelRim:       ui.RGBA(255, 255, 255, 0.65),
		CardBg:         cardBg,
		CardBgHover:    cardBgHover,
		CardBorder:     cardBorder,
		CardTopRim:     ui.RGBA(255, 255, 255, 0.78),
		ActiveBg:       accent.Alpha(0.16),
		ActiveBorder:   accent.Alpha(0.68),
		ActiveText:     accent.Mix(black, 0.18),
		InputBg:        inputBg,
		InputBorder:    ui.RGBA(0, 0, 0, 0.11),
		Divider:        ui.RGBA(0, 0, 0, 0.09),
		SubtleBtnBg:    ui.RGBA(0, 0, 0, 0.055),
		SubtleBtnHover: ui.RGBA(0, 0, 0, 0.095),
		SubtleBorder:   ui.RGBA(0, 0, 0, 0.09),
		BadgeSuccessBg: ui.RGBA(34, 197, 94, 0.15),
		BadgeSuccessBd: ui.RGBA(22, 163, 74, 0.30),
		BadgeSuccessFg: ui.RGB(18, 124, 62),
		BadgeInfoBg:    accent.Alpha(0.14),
		BadgeInfoBd:    accent.Alpha(0.28),
		BadgeInfoFg:    accent.Mix(black, 0.22),
	}
}
