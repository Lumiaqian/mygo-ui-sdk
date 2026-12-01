package tahoe

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

const panelCornerRadius = 26
const cardCornerRadius = 18

func ContentPanel(c *ui.Context, w *mygo.Window) ui.Element {
	radius := WindowRadius(w, panelCornerRadius)
	p := CurrentPalette(c)
	return ui.Column(c).Fill().Radius(radius).Background(ContentColor(p.Dark)).TextColor(p.Text)
}
func glassTintSpecForMode(level GlassLevel, dark bool) (ui.Color, string) {
	switch level {
	case "clear":
		if dark {
			return ui.Color{}, ""
		}
		return ui.RGBA(248, 250, 255, 0.28), "rgba(248, 250, 255, 0.28)"
	case "frosted":
		if dark {
			return ui.RGBA(18, 20, 28, 0.48), "rgba(18, 20, 28, 0.48)"
		}
		return ui.RGBA(250, 252, 255, 0.68), "rgba(250, 252, 255, 0.68)"
	default:
		if dark {
			return ui.RGBA(18, 20, 28, 0.18), "rgba(18, 20, 28, 0.18)"
		}
		return ui.RGBA(248, 250, 255, 0.48), "rgba(248, 250, 255, 0.48)"
	}
}
func glassTintColor(level GlassLevel, dark bool) ui.Color {
	col, _ := glassTintSpecForMode(level, dark)
	return col
}
func panelSurfaceWash(level GlassLevel, dark bool) ui.Color {
	if dark {
		return ui.Color{}
	}
	switch level {
	case "clear":
		return ui.RGBA(255, 255, 255, 0.20)
	case "frosted":
		return ui.RGBA(252, 253, 255, 0.48)
	default:
		return ui.RGBA(250, 252, 255, 0.34)
	}
}
func activeGlassStyle(c *ui.Context) glass.Style {
	if CurrentConfig(c).GlassLevel == "clear" {
		return glass.Clear
	}
	return glass.Regular
}
func Card(c *ui.Context, el ui.Element) ui.Element {
	p := CurrentPalette(c)
	return el.
		Radius(cardCornerRadius).
		Background(p.CardBg).
		Border(1, p.CardBorder).
		InsetShadow(0, 1, 0, 0, p.CardTopRim)
}
func Hairline(c *ui.Context) {
	ui.Box(c).Height(1).Background(CurrentPalette(c).Divider)
}
func GlassPanel(c *ui.Context, el ui.Element) ui.Element {
	p := CurrentPalette(c)
	st := CurrentConfig(c)
	if c.Preferences().ReduceTransparency {
		return el.Fill().Radius(panelCornerRadius).Background(ContentColor(p.Dark)).Border(1, p.PanelRim)
	}
	el.Fill().Radius(panelCornerRadius).TextColor(p.Text)
	if c.Vibrancy() {
		if wash := panelSurfaceWash(st.GlassLevel, p.Dark); wash.A > 0 {
			el.Background(wash)
		}
		return el.Border(1, p.PanelRim)
	}
	style, clarity := glass.Regular, float32(0.30)
	switch st.GlassLevel {
	case "clear":
		style, clarity = glass.Clear, 0.78
	case "frosted":
		clarity = 0
	}
	return el.Material(glass.Glass{
		Style:   style,
		Clarity: clarity,
		Tint:    glassTintColor(st.GlassLevel, p.Dark),
	}).Border(1, p.PanelRim).InsetShadow(0, 1, 0, 0, p.CardTopRim)
}
func liquidGlassCapsule(c *ui.Context, el ui.Element, radius float32, native bool) ui.Element {
	p := CurrentPalette(c)
	tint := glassTintColor(CurrentConfig(c).GlassLevel, p.Dark)
	if c.Preferences().ReduceTransparency {
		return el.Radius(radius).Background(ContentColor(p.Dark)).Border(1, p.PanelRim)
	}
	el.Radius(radius).Material(glass.Glass{
		Style:  activeGlassStyle(c),
		Tint:   tint,
		Native: native,
	})
	if !native {
		shadowCol := ui.RGBA(0, 0, 0, 0.14)
		if p.Dark {
			shadowCol = ui.RGBA(0, 0, 0, 0.34)
		}
		el.Border(1, p.PanelRim).Shadow(0, 4, 14, 0, shadowCol)
	}
	return el
}
func FloatingCapsule(c *ui.Context, row ui.Element, radius float32, rim ui.Color) ui.Element {
	if c.Preferences().ReduceTransparency || !c.Vibrancy() {
		return liquidGlassCapsule(c, row, radius, false).Border(1, rim)
	}
	p := CurrentPalette(c)
	return row.Radius(radius).Border(1, rim).Background(panelSurfaceWash(CurrentConfig(c).GlassLevel, p.Dark))
}
// GlassGroup lays out independent panes. Let add supply the pane material;
// place buttons that draw their own chrome directly in a row.
func GlassGroup(c *ui.Context, radius, gap float32, fn func(add func(ui.Element) ui.Element)) {
	if c.Preferences().ReduceTransparency || c.Vibrancy() {
		row := ui.Row(c).Gap(gap).AlignItems(ui.Center)
		row.Children(func() {
			fn(func(e ui.Element) ui.Element { return e })
		})
		return
	}
	p := CurrentPalette(c)
	tint := ui.RGBA(255, 255, 255, 0.16)
	if p.Dark {
		tint = ui.RGBA(20, 22, 30, 0.24)
	}
	ui.Row(c).Gap(gap).AlignItems(ui.Center).Children(func() {
		fn(func(e ui.Element) ui.Element {
			return e.Radius(radius).Material(glass.Glass{Style: activeGlassStyle(c), Tint: tint})
		})
	})
}

// MediaGlass styles an overlay on photographic or video content.
func MediaGlass(c *ui.Context, el ui.Element) ui.Element {
	white := ui.RGB(255, 255, 255)
	el.TextColor(white)
	if c.Preferences().ReduceTransparency {
		el.Background(ui.RGB(32, 32, 36))
	} else {
		el.Material(glass.Glass{Style: glass.Clear, Tint: ui.RGBA(0, 0, 0, 0.35)})
	}
	if c.Preferences().HighContrast {
		el.Border(1, white)
	}
	return el
}

// MediaPill draws a compact caption over media content.
func MediaPill(c *ui.Context, label string) ui.Element {
	pill := MediaGlass(c, ui.Row(c).Radius(999).Padding(3, 9).AlignSelf(ui.Start))
	pill.Children(func() {
		ui.Text(c, label).FontSize(TextSize(c, 12)).FontWeight(600).NoWrap().TextColor(ui.RGB(255, 255, 255))
	})
	return pill
}
