package tahoe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const inputCornerRadius = 12

// PrimaryChrome applies accent chrome with a visible high-contrast outline.
func PrimaryChrome(el ui.Element, radius float32) ui.Element {
	return primaryChrome(el, func() float32 { return radius })
}

func primaryChrome(el ui.Element, radius func() float32) ui.Element {
	palette := paletteReader()
	prefs := ui.Current().Preferences
	return el.Style(s.Radius(radius),
		s.Background(ui.AnimateColorTo(func() s.Color { return palette().Accent }, ColorMorph()).Get),
		s.Shadow(s.BoxShadow{Y: 1, Color: s.RGBA(255, 255, 255, .24), Inset: true}),
		s.Dynamic(func() s.Attr {
			if prefs().HighContrast {
				return s.Of(s.BorderWidth(1), s.BorderColor(palette().Text))
			}
			return s.Attr{}
		}))
}

// SecondaryChrome applies neutral chrome, including hover and contrast states.
func SecondaryChrome(el ui.Element, radius float32) ui.Element {
	return secondaryChrome(el, func() float32 { return radius })
}

func secondaryChrome(el ui.Element, radius func() float32) ui.Element {
	palette := paletteReader()
	prefs := ui.Current().Preferences
	return el.Style(s.Radius(radius), ui.Animate(&ui.Transition{Animation: ColorMorph(), Colors: true}),
		s.Dynamic(func() s.Attr {
			p, pr := palette(), prefs()
			normal, hover := s.RGBA(255, 255, 255, .74), s.RGBA(255, 255, 255, .94)
			border, hoverBorder := s.RGBA(0, 0, 0, .095), s.RGBA(0, 0, 0, .14)
			rim, shade := s.RGBA(255, 255, 255, .85), s.RGBA(0, 0, 0, .06)
			if p.Dark {
				normal, hover = s.RGBA(255, 255, 255, .09), s.RGBA(255, 255, 255, .16)
				border, hoverBorder = s.RGBA(255, 255, 255, .14), s.RGBA(255, 255, 255, .22)
				rim, shade = s.RGBA(255, 255, 255, .14), s.RGBA(0, 0, 0, .18)
			}
			if pr.ReduceTransparency {
				normal = normal.Over(ContentColor(p.Dark))
				hover = hover.Over(ContentColor(p.Dark))
			}
			if pr.HighContrast {
				border, hoverBorder = p.SubtleBorder, p.SubtleBorder
			}
			return s.Of(s.Background(normal), s.BorderWidth(1), s.BorderColor(border),
				s.Shadow(s.BoxShadow{Y: 1, Color: rim, Inset: true}, s.BoxShadow{Y: 1, Blur: 2.5, Color: shade}),
				s.Hover(s.Background(hover), s.BorderColor(hoverBorder)))
		}))
}

func ActiveChipChrome(el ui.Element, radius float32) ui.Element {
	palette := paletteReader()
	return el.Style(s.Radius(radius), s.Dynamic(func() s.Attr {
		p := palette()
		return s.Of(s.Background(p.ActiveBg), s.BorderWidth(1), s.BorderColor(p.ActiveBorder),
			s.Shadow(s.BoxShadow{Y: 1, Color: p.CardTopRim, Inset: true}))
	}))
}

// StatusBadge draws a text-scaled status capsule.
func StatusBadge(text string, success bool) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	palette := paletteReader()
	prefs := ui.Current().Preferences
	height := textSize(22)
	pill := ui.Row().Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Padding(0, 9), s.Shrink(0), s.Height(height),
		s.Radius(func() float32 { return height() / 2 }),
		ui.Animate(&ui.Transition{Animation: SpringSnappy(), Colors: true}),
		s.Enter(s.Scale(.88), s.Opacity(0)), s.Exit(s.Scale(.88), s.Opacity(0)),
		s.Dynamic(func() s.Attr {
			p := palette()
			bg, border, fg := p.BadgeInfoBg, p.BadgeInfoBd, p.BadgeInfoFg
			if success {
				bg, border, fg = p.BadgeSuccessBg, p.BadgeSuccessBd, p.BadgeSuccessFg
			}
			if prefs().HighContrast {
				border = fg
			}
			return s.Of(s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.TextColor(fg))
		}))
	pill.Children(func() {
		ui.Text(text).Style(s.FontSize(textSize(11)), s.FontWeight(500), s.NoWrap(true))
	})
	return pill
}

// TextInput styles the native editor. Its default font follows the scoped theme.
func TextInput(value *ui.Signal[string]) *ui.TextInputElement {
	palette := paletteReader()
	prefs := ui.Current().Preferences
	theme := themeReader()
	input := ui.TextInputBase(value)
	input.Style(s.FontSize(func() float32 { return theme().WithPreferences(prefs()).FontSize }), s.Padding(5, 9), s.Radius(inputCornerRadius), s.MinWidth(0), s.Dynamic(func() s.Attr {
		p := palette()
		bg, bd := p.InputBg, p.InputBorder
		if p.Dark {
			bg, bd = s.RGB(28, 29, 33), s.RGB(93, 95, 104)
		}
		hover := p.SubtleBorder
		if prefs().HighContrast {
			bd, hover = p.Text, p.Text
		}
		return s.Of(s.Background(bg), s.TextColor(p.Text), s.PlaceholderColor(p.TextSecondary), s.CaretColor(p.Accent),
			s.BorderWidth(1), s.BorderColor(bd), s.Hover(s.BorderColor(hover)), s.Focused(s.BorderColor(p.Accent)))
	}))
	return input
}

func ToolbarDivider() {
	palette := paletteReader()
	ui.Box().Style(s.Width(1), s.Height(18), s.Margin(0, 3), s.Shrink(0),
		s.Background(func() s.Color { return palette().Divider }))
}

func IconToolButton[V ui.BoolValue](ic *ui.SVG, label, tip string, active V, disabled bool) ui.Element {
	return IconToolControl(ic, label, tip, active, disabled, s.Transparent)
}

// IconToolControl scales the toolbar target up to 34 points.
func IconToolControl[V ui.BoolValue](ic *ui.SVG, label, tip string, active V, disabled bool, tint s.Color) ui.Element {
	palette := paletteReader()
	size := textSize(26)
	side := func() float32 { return min(34, size()) }
	radius := func() float32 { return side() / 2 }
	btn := ui.ButtonBase().Role(ui.RoleToggleButton).Checked(active).
		Disabled(disabled).DimDisabled(false).Label(label).Tooltip(tip).
		Style(s.Width(side), s.Height(side), s.Radius(radius), s.Shrink(0), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				p := palette()
				ink := p.Text
				if tint.A > 0 {
					ink = tint
				}
				return s.Of(s.TextColor(ink),
					s.Hover(s.Background(p.SubtleBtnHover), s.BorderWidth(1), s.BorderColor(p.SubtleBorder)),
					s.Checked(s.Background(p.ActiveBg), s.BorderWidth(1), s.BorderColor(p.ActiveBorder), s.TextColor(p.ActiveText)),
					s.Disabled(s.TextColor(p.TextMuted.Alpha(.55))))
			}))
	if !disabled {
		buttonPressChrome(btn)
	}
	btn.Children(func() {
		if ic != nil {
			ui.Icon(ic).Style(s.FontSize(func() float32 { return side() * (15.5 / 26) })).AccessHidden(true)
		}
	})
	return btn
}

func buttonPressChrome(el ui.Element) {
	el.Style(s.Cursor(s.CursorPointer), ui.Animate(&ui.Transition{Animation: SpringPop()}), s.Pressed(s.Scale(.96)))
}

func PillButton(ic *ui.SVG, label, tip string, h, padX, iconSize, fontSize float32, primary, subtleBg bool) ui.Element {
	return PillButtonLabeled(ic, label, label, tip, h, padX, iconSize, fontSize, primary, subtleBg)
}

func PillButtonLabeled(ic *ui.SVG, text, accessLabel, tip string, h, padX, iconSize, fontSize float32, primary, subtleBg bool) ui.Element {
	palette := paletteReader()
	height := textSize(h)
	radius := func() float32 { return height() / 2 }
	btn := ui.ButtonBase().Label(accessLabel).Tooltip(tip).
		Style(s.Height(height), s.Padding(0, padX), s.Gap(4), s.Align(s.Center), s.Radius(radius), s.Shrink(0))
	switch {
	case primary:
		primaryChrome(btn, radius)
	case subtleBg:
		secondaryChrome(btn, radius)
	default:
		btn.Style(s.Dynamic(func() s.Attr { return s.Hover(s.Background(palette().SubtleBtnHover)) }))
	}
	buttonPressChrome(btn)
	btn.Style(s.TextColor(func() s.Color {
		p := palette()
		if primary {
			return p.AccentText
		}
		return p.Text
	})).Children(func() {
		if ic != nil {
			ui.Icon(ic).Style(s.FontSize(textSize(iconSize))).AccessHidden(true)
		}
		ui.Text(text).Style(s.FontSize(textSize(fontSize)), s.FontWeight(500), s.NoWrap(true))
	})
	return btn
}

// PillStyle selects the metrics and chrome of a standard action.
type PillStyle uint8

const (
	Secondary PillStyle = iota
	Primary
	Compact
)

func (style PillStyle) Button(icon *ui.SVG, label, tip string) ui.Element {
	if style == Compact {
		return PillButton(icon, label, tip, 26, 10, 11.5, 11, false, true)
	}
	return PillButton(icon, label, tip, 28, 9, 14, 12, style == Primary, true)
}
