package tahoe

import (
	"github.com/Lumiaqian/mygo-ui-sdk/behaviors"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"math"
)

const inputCornerRadius = 12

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
	const knobTravel = 48 - 2*3 - 20 // track width minus both insets and the resting knob
	track := behaviors.SwitchTrack(c.Key("sw-row-"+key), target, behaviors.SwitchTrackOptions{Label: label, Max: knobTravel})
	row := track.Switch.
		AlignItems(ui.Center).
		Gap(12).
		Cursor(ui.CursorPointer)

	row.Children(func() {
		ui.Text(c, label).FontSize(TextSize(c, 12.5)).Grow(1).TextColor(p.Text)
		box := ui.Box(c.Key("sw-knob-"+key)).Size(48, 26).Radius(13).Shrink(0)
		x, l := lensMotion(c, box, track.Target, track.Active, row.Pressed())
		base := ContentColor(p.Dark).Mix(p.Text, 0.16)
		box.Background(base.MixOklab(p.Accent, x/knobTravel))
		if c.Preferences().HighContrast {
			box.Border(1, p.Text)
		}
		box.Children(func() {
			lens := ui.Box(c).Absolute().Left(3+x-4*l).Top(3-4*l).Size(20+8*l, 20+8*l).Radius(999).PassThrough()
			styleLens(c, lens, l, ui.RGB(255, 255, 255))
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
func lensMotion(c *ui.Context, el ui.Element, target float32, dragging, pressed bool) (float32, float32) {
	if c.Preferences().ReduceMotion {
		return target, 0
	}
	x := el.AnimateTo("lens-position", target, ui.Smooth)
	if dragging {
		x = target
	}
	return x, lensSwell(c, el, dragging || pressed || math.Abs(float64(x-target)) > 0.3)
}

func lensSwell(c *ui.Context, el ui.Element, active bool) float32 {
	if c.Preferences().ReduceTransparency {
		return 0
	}
	return el.AnimateTo("lens-swell", boolFloat(active && !c.Preferences().ReduceMotion), ui.Smooth)
}

func styleLens(c *ui.Context, el ui.Element, swell float32, solid ui.Color) {
	p := CurrentPalette(c)
	if swell < 0.01 || c.Preferences().ReduceTransparency {
		el.Background(solid)
	} else {
		el.Material(glass.Glass{Style: glass.Clear, Tint: solid.Alpha(.85 - .6*swell)})
	}
	border := p.InputBorder
	if c.Preferences().HighContrast {
		border = p.Text
	}
	el.Border(1, border).Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .15))
}

func renderSegmented(c *ui.Context, groupID string, selected int, labels []string, compact bool) int {
	if len(labels) == 0 {
		return -1
	}
	p := CurrentPalette(c)
	h, fs, padding := float32(24), float32(11.5), float32(11)
	if compact {
		h, fs, padding = 22, 11, 9
	}
	h, fs = TextSize(c, h), TextSize(c, fs)
	var width float32
	for _, label := range labels {
		w, _ := c.MeasureText(0, ui.Span{Text: label, Size: fs * 1.08, Weight: 600})
		width = max(width, w)
	}
	width = float32(math.Ceil(float64(width + 2*TextSize(c, padding))))
	// Item order mirrors in RTL, while pointer deltas and Left are physical.
	visualIndex := func(i int) int {
		if c.Direction() == ui.RightToLeft {
			return len(labels) - 1 - i
		}
		return i
	}
	sel := selected
	seg := behaviors.SegmentedGroup(c.Key(groupID+"-track"), &sel, behaviors.SegmentedGroupOptions{Label: groupID, Labels: labels})
	bg := ContentColor(p.Dark).Mix(p.Text, .08)
	border := p.InputBorder
	if c.Preferences().HighContrast {
		border = p.Text
	}
	const pad, dragThreshold = 3, 3
	travel := float32(len(labels)-1) * width
	track := seg.Track.Size(2*pad+float32(len(labels))*width, h+2*pad).Padding(pad).Radius(999).Background(bg).Border(1, border).Shrink(0)
	displayed := ui.Local(track, "lens-displayed", func() float32 { return float32(visualIndex(sel)) * width })
	track.Children(func() {
		opts := make([]ui.Element, len(labels))
		var drag behaviors.TrackDragResult
		for i := range labels {
			opt := seg.Segment(i).Size(width, h).Shrink(0).Center().ZIndex(1)
			opts[i] = opt
			d := behaviors.TrackDrag(c, opt, "lens-drag", *displayed, false, behaviors.TrackDragOptions{Max: travel, Threshold: dragThreshold})
			if d.Active || d.Released {
				drag = d
			}
		}
		if drag.WasDrag {
			sel = visualIndex(int(drag.Pos/width + .5))
			opts[sel].Focus(ui.FocusOptions{PreventScroll: true})
		}
		dragging := drag.Active && drag.Moved > dragThreshold
		target := float32(visualIndex(sel)) * width
		var x float32
		if dragging {
			// The release spring starts at the lens position the user last saw.
			x = track.Jump("lens-position", drag.Pos)
		} else if target == *displayed {
			x = track.Jump("lens-position", target)
		} else {
			spring := ui.Smooth
			// Scale the starting speed to the remaining distance so a retarget
			// cannot inherit momentum away from or past the newly selected segment.
			spring.Spring.Velocity = target - *displayed
			x = track.AnimateTo("lens-position", target, spring)
		}
		x = min(travel, max(0, x))
		*displayed = x
		l := lensSwell(c, track, dragging || opts[sel].Pressed() || math.Abs(float64(x-target)) > 0.3)
		lens := ui.Box(c).Absolute().Left(pad+x-2*l).Top(pad-2*l).Size(width+4*l, h+4*l).Radius(999).PassThrough()
		thumb := ui.RGB(255, 255, 255)
		if p.Dark {
			thumb = ui.RGB(96, 98, 105)
		}
		styleLens(c, lens, l, thumb)
		for i, label := range labels {
			distance := float32(math.Abs(float64(float32(visualIndex(i))*width-x))) / width
			mag := 1 + .08*l*max(0, 1-distance)
			opts[i].Checked(i == sel).Children(func() { ui.Text(c, label).FontSize(fs * mag).FontWeight(600).NoWrap().TextColor(p.Text) })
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
	if p.Dark {
		inp.Background(ui.RGB(28, 29, 33)).PlaceholderColor(p.TextSecondary)
		bd = ui.RGB(93, 95, 104)
	}
	if c.Preferences().HighContrast {
		bd = p.Text
	}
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
