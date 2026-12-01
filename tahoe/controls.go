package tahoe

import (
	"fmt"
	"github.com/Lumiaqian/mygo-ui-sdk/behaviors"
	"github.com/egoist/mygo/ui"
)

const inputCornerRadius = 12

type segMatchKey struct{ id string }

func PrimaryChrome(c *ui.Context, el ui.Element, radius float32) ui.Element {
	p := CurrentPalette(c)
	col := el.AnimateColor("prim-bg", p.Accent, ColorMorph())
	return el.Radius(radius).
		Background(col).
		InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.24))
}
func SecondaryChrome(c *ui.Context, el ui.Element, hovered bool, radius float32) ui.Element {
	p := CurrentPalette(c)
	bg := ui.RGBA(255, 255, 255, 0.74)
	bd := ui.RGBA(0, 0, 0, 0.095)
	topRim := ui.RGBA(255, 255, 255, 0.85)
	shadowCol := ui.RGBA(0, 0, 0, 0.06)
	if p.Dark {
		bg = ui.RGBA(255, 255, 255, 0.09)
		bd = ui.RGBA(255, 255, 255, 0.14)
		topRim = ui.RGBA(255, 255, 255, 0.14)
		shadowCol = ui.RGBA(0, 0, 0, 0.18)
	}
	if hovered {
		if p.Dark {
			bg = ui.RGBA(255, 255, 255, 0.16)
			bd = ui.RGBA(255, 255, 255, 0.22)
		} else {
			bg = ui.RGBA(255, 255, 255, 0.94)
			bd = ui.RGBA(0, 0, 0, 0.14)
		}
	}
	if c.Preferences().ReduceTransparency {
		bg = ContentColor(p.Dark).Mix(ui.RGB(bg.R, bg.G, bg.B), float32(bg.A)/255)
	}
	if c.Preferences().HighContrast {
		bd = p.SubtleBorder
	}
	return el.Radius(radius).
		Background(el.AnimateColor("sec-bg", bg, ColorMorph())).
		Border(1, el.AnimateColor("sec-bd", bd, ColorMorph())).
		InsetShadow(0, 1, 0, 0, topRim).
		Shadow(0, 1, 2.5, 0, shadowCol)
}
func ActiveChipChrome(c *ui.Context, el ui.Element, radius float32) ui.Element {
	p := CurrentPalette(c)
	return el.Radius(radius).
		Background(p.ActiveBg).
		Border(1, p.ActiveBorder).
		InsetShadow(0, 1, 0, 0, p.CardTopRim)
}
func Switch(c *ui.Context, key string, on *bool, label string) bool {
	p := CurrentPalette(c)
	var fallback bool
	target := on
	if target == nil {
		target = &fallback
	}
	track := behaviors.SwitchTrack(c.Key("sw-row-"+key), target, behaviors.SwitchTrackOptions{Label: label, Max: 18})
	row := track.Switch.
		AlignItems(ui.Center).
		Gap(12).
		Cursor(ui.CursorPointer)

	val := *target
	row.Children(func() {
		ui.Text(c, label).FontSize(TextSize(c, 12.5)).Grow(1).TextColor(p.Text)
		knobBox := ui.Box(c.Key("sw-knob-"+key)).Size(42, 24).Radius(12).Shrink(0)
		targetTrack := p.InputBg
		targetBorder := p.InputBorder
		if val {
			targetTrack = p.Accent
			targetBorder = p.Accent.Alpha(0.90)
		}
		trackCol := knobBox.AnimateColor("sw-tr", targetTrack, ColorMorph())
		borderCol := knobBox.AnimateColor("sw-bd", targetBorder, ColorMorph())
		pos := knobBox.AnimateTo("sw-pos", track.Progress, SpringSnappy())
		stretch := knobBox.AnimateTo("sw-press", boolFloat(row.Pressed()), SpringPop())
		knobBox.Background(trackCol).Border(1, borderCol).InsetShadow(0, 1, 0, 0, p.CardTopRim)
		knobBox.Draw(func(painter *ui.Painter, r ui.Rect) {
			const pad = float32(2.5)
			h := r.H - pad*2
			w := h + 5 + stretch*4
			travel := max(float32(0), r.W-pad*2-w)
			kx := r.X + pad + travel*min(1, max(0, pos))
			ky := r.Y + pad
			pill := ui.Rect{X: kx, Y: ky, W: w, H: h}
			painter.Shadow(pill, h/2, 0, 1.5, 4, 0, ui.RGBA(0, 0, 0, 0.24))
			fill := ui.RGB(255, 255, 255)
			if stretch > 0.1 {
				fill = ui.RGBA(255, 255, 255, 0.92)
			}
			painter.Fill(pill, fill, h/2)
		})
	})
	return track.Changed
}
func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
func Segmented(c *ui.Context, groupID string, selected int, labels []string) int {
	return renderSegmented(c, groupID, selected, labels, false)
}
func CompactSegmented(c *ui.Context, groupID string, selected int, labels []string) int {
	return renderSegmented(c, groupID, selected, labels, true)
}
func renderSegmented(c *ui.Context, groupID string, selected int, labels []string, compact bool) int {
	p := CurrentPalette(c)

	trackH, pad, optH, optPadX, fs := float32(30), float32(3), float32(24), float32(11), float32(11.5)
	if compact {
		trackH, pad, optH, optPadX, fs = 26, 2, 22, 9, 11
	}
	trackH = TextSize(c, trackH)
	optH = TextSize(c, optH)
	trackR := trackH * 0.5
	optR := optH * 0.5

	trackBg := ui.RGBA(0, 0, 0, 0.055)
	trackBd := ui.RGBA(0, 0, 0, 0.05)
	if p.Dark {
		trackBg = ui.RGBA(255, 255, 255, 0.07)
		trackBd = ui.RGBA(255, 255, 255, 0.07)
	}
	if c.Preferences().HighContrast {
		trackBd = p.CardBorder
	}
	sel := selected
	seg := behaviors.SegmentedGroup(c.Key(groupID+"-track"), &sel, behaviors.SegmentedGroupOptions{
		Label:  groupID,
		Labels: labels,
	})
	track := seg.Track.
		Height(trackH).
		Padding(pad, pad).
		Gap(2).
		AlignItems(ui.Center).
		Radius(trackR).
		Background(trackBg).
		Border(1, trackBd).
		Shrink(0)
	track.Children(func() {
		for i, lbl := range labels {
			i, lbl := i, lbl
			active := i == sel
			opt := seg.Segment(i).
				Height(optH).
				Radius(optR).
				Cursor(ui.CursorPointer).
				Shrink(0)
			if opt.Pressed() && !c.Preferences().ReduceMotion {
				sc := opt.AnimateTo("seg-sc", 0.96, SpringPop())
				opt.Scale(sc, sc)
			} else {
				sc := opt.AnimateTo("seg-sc", 1.0, SpringPop())
				if sc < 0.999 && !c.Preferences().ReduceMotion {
					opt.Scale(sc, sc)
				}
			}
			if !active && opt.Hovered() {
				hovBg := ui.RGBA(0, 0, 0, 0.04)
				if p.Dark {
					hovBg = ui.RGBA(255, 255, 255, 0.07)
				}
				opt.Background(hovBg)
			}
			opt.Children(func() {
				if active {
					thumbBg := ui.RGBA(255, 255, 255, 0.96)
					thumbBd := ui.RGBA(0, 0, 0, 0.07)
					shadowCol := ui.RGBA(0, 0, 0, 0.10)
					topRim := ui.RGBA(255, 255, 255, 0.72)
					if p.Dark {
						thumbBg = ui.RGBA(255, 255, 255, 0.19)
						thumbBd = ui.RGBA(255, 255, 255, 0.15)
						shadowCol = ui.RGBA(0, 0, 0, 0.28)
						topRim = ui.RGBA(255, 255, 255, 0.22)
					}
					ui.Box(c.Key(fmt.Sprintf("%s-thumb-%d", groupID, i))).
						Absolute().Fill().
						Radius(optR).
						Background(thumbBg).
						Border(1, thumbBd).
						InsetShadow(0, 1, 0, 0, topRim).
						Shadow(0, 1.5, 4, 0, shadowCol).
						ZIndex(0).
						IgnoreInput(true).
						Transition(ui.ElementTransition{
							Match:     segMatchKey{id: groupID},
							Animation: new(SpringSnappy()),
						})
				}
				txtCol := p.TextSecondary
				fw := 500
				if active {
					if p.Dark {
						txtCol = ui.RGB(255, 255, 255)
					} else {
						txtCol = p.Text
					}
					fw = 600
				} else if opt.Hovered() {
					txtCol = p.Text
				}
				ui.Box(c).FillHeight().Padding(0, optPadX).AlignItems(ui.Center).Justify(ui.Center).ZIndex(1).Children(func() {
					ui.Text(c, lbl).FontSize(TextSize(c, fs)).FontWeight(fw).NoWrap().TextColor(txtCol)
				})
			})
		}
	})
	if seg.Changed() {
		return sel
	}
	return -1
}
func StatusBadge(c *ui.Context, text string, success bool) {
	if text == "" {
		return
	}
	p := CurrentPalette(c)
	bg, bd, fg := p.BadgeInfoBg, p.BadgeInfoBd, p.BadgeInfoFg
	if success {
		bg, bd, fg = p.BadgeSuccessBg, p.BadgeSuccessBd, p.BadgeSuccessFg
	}
	pill := ui.Row(c.Key("status-badge-pill")).
		Height(TextSize(c, 22)).Padding(0, 9).Gap(4).AlignItems(ui.Center).Radius(11).
		Transition(ui.ElementTransition{
			Animation: new(SpringSnappy()),
			Enter:     &ui.Motion{Scale: 0.88, Blur: 3},
			Exit:      &ui.Motion{Scale: 0.88, Blur: 3},
		})
	animBg := pill.AnimateColor("sb-bg", bg, ColorMorph())
	animBd := pill.AnimateColor("sb-bd", bd, ColorMorph())
	animFg := pill.AnimateColor("sb-fg", fg, ColorMorph())
	pill.Background(animBg).
		Border(1, animBd).
		Children(func() {
			ui.Text(c, text).FontSize(TextSize(c, 11)).FontWeight(500).NoWrap().
				TextColor(animFg).
				ContentTransition(ui.ContentTransition{Morph: true})
		})
}
func TextInput(c *ui.Context, value *string) ui.Element {
	p := CurrentPalette(c)
	inp := ui.TextInputBase(c, value).
		FontSize(TextSize(c, c.Theme().FontSize)).Padding(5, 9).
		Radius(inputCornerRadius).
		Background(p.InputBg).
		TextColor(p.Text).
		CaretColor(p.Accent)
	bd := p.InputBorder
	if inp.Focused() {
		bd = p.Accent
	} else if inp.Hovered() {
		bd = p.SubtleBorder
	}
	return inp.Border(1, bd)
}
func ToolbarDivider(c *ui.Context) {
	ui.Box(c).Size(1, 18).Margin(0, 3).Shrink(0).Background(CurrentPalette(c).Divider)
}
func IconToolButton(c *ui.Context, ic *ui.SVG, label, tip string, active, disabled bool) bool {
	return IconToolControl(c, ic, label, tip, active, disabled, ui.Transparent).Clicked() && !disabled
}
func IconToolControl(c *ui.Context, ic *ui.SVG, label, tip string, active, disabled bool, tint ui.Color) ui.Element {
	p := CurrentPalette(c)
	btn := ui.ButtonBase(c).
		Role(ui.RoleToggleButton).
		Checked(active).
		Disabled(disabled).
		DimDisabled(false).
		Label(label).
		Tooltip(tip).
		Size(26, 26).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Radius(13).
		Shrink(0)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
		targetScale := float32(1.0)
		if btn.Pressed() {
			targetScale = 0.96
		}
		if sc := btn.AnimateTo("btn-sc", targetScale, SpringPop()); sc != 1.0 && !c.Preferences().ReduceMotion {
			btn.Scale(sc, sc)
		}
	}
	hovered := !disabled && btn.Hovered()
	switch {
	case active:
		ActiveChipChrome(c, btn, 13)
	case hovered:
		SecondaryChrome(c, btn, true, 13)
	}
	btn.Children(func() {
		col := p.Text
		if disabled {
			col = ui.Color{R: p.TextMuted.R, G: p.TextMuted.G, B: p.TextMuted.B, A: uint8(float32(p.TextMuted.A) * 0.55)}
		} else if active {
			col = p.ActiveText
		} else if tint.A > 0 {
			col = tint
		}
		size := float32(15.5)
		ui.Icon(c, ic).FontSize(size).TextColor(col)
	})
	return btn
}
func PillButton(c *ui.Context, ic *ui.SVG, label, tip string, h, padX, iconSize, fontSize float32, primary, subtleBg bool) bool {
	return PillButtonLabeled(c, ic, label, label, tip, h, padX, iconSize, fontSize, primary, subtleBg)
}
func PillButtonLabeled(c *ui.Context, ic *ui.SVG, text, accessLabel, tip string, h, padX, iconSize, fontSize float32, primary, subtleBg bool) bool {
	p := CurrentPalette(c)
	h = TextSize(c, h)
	rad := h * 0.5
	el := ui.ButtonBase(c).
		Label(accessLabel).
		Height(h).
		Padding(0, padX).
		Gap(4).
		AlignItems(ui.Center).
		Radius(rad).
		Shrink(0).
		Cursor(ui.CursorPointer)
	if tip != "" {
		el.Tooltip(tip)
	}
	targetScale := float32(1.0)
	if el.Pressed() {
		targetScale = 0.96
	}
	if sc := el.AnimateTo("btn-sc", targetScale, SpringPop()); sc != 1.0 && !c.Preferences().ReduceMotion {
		el.Scale(sc, sc)
	}
	hovered := el.Hovered()
	switch {
	case primary:
		PrimaryChrome(c, el, rad)
	case hovered || subtleBg:
		SecondaryChrome(c, el, hovered, rad)
	}
	el.Children(func() {
		col := p.Text
		if primary {
			col = p.AccentText
		}
		if ic != nil {
			ui.Icon(c, ic).FontSize(iconSize).TextColor(col)
		}
		ui.Text(c, text).FontSize(TextSize(c, fontSize)).FontWeight(500).NoWrap().TextColor(col)
	})
	return el.Clicked()
}

// PillStyle selects the metrics and chrome of a standard action.
type PillStyle uint8

const (
	Secondary PillStyle = iota
	Primary
	Compact
)

func (style PillStyle) Button(c *ui.Context, icon *ui.SVG, label, tip string) bool {
	if style == Compact {
		return PillButton(c, icon, label, tip, 26, 10, 11.5, 11, false, true)
	}
	return PillButton(c, icon, label, tip, 28, 9, 14, 12, style == Primary, true)
}
