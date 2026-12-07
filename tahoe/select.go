package tahoe

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectOptions configures the accessible trigger and its localized choices.
type SelectOptions struct {
	Key, Label     string
	Options        []string
	MinWidth       float32
	Chevron, Check *ui.SVG
}

var defaultChevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="M4 6l4-4 4 4m-8 4 4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
var defaultCheck = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path d="m3 8 3.2 3.2L13 4.4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`))

// Select draws a Tahoe trigger and styles MyGo's retained select popup.
func Select(selected *ui.Signal[int], opts SelectOptions) ui.Element {
	if selected == nil {
		selected = ui.NewSignal(0)
	}
	if opts.MinWidth <= 0 {
		opts.MinWidth = 144
	}
	if opts.Label == "" {
		opts.Label = opts.Key
	}
	if opts.Check == nil {
		opts.Check = defaultCheck
	}
	c := ui.Current()
	palette := paletteReader()
	font := textSize(12)
	baseHeight := textSize(26)
	height := func() float32 { return max(28, baseHeight()) }
	const chevronSize = 11
	iconSize := textSize(chevronSize)
	value := func() string {
		if i := selected.Get(); i >= 0 && i < len(opts.Options) {
			return opts.Options[i]
		}
		return ""
	}
	width := func() float32 {
		var textWidth float32
		for _, label := range opts.Options {
			layout := c.ShapeText(label, s.Of(s.FontSize(font()), s.FontWeight(500)), 0)
			textWidth = max(textWidth, layout.Width)
		}
		return max(opts.MinWidth, float32(math.Ceil(float64(textWidth)))+2*12+iconSize()+8)
	}
	sel := ui.SelectBase(selected)
	trigger := sel.Trigger.Key(opts.Key).Label(opts.Label).Value(value).Disabled(len(opts.Options) == 0).
		Style(s.Width(width), s.MaxWidth(s.Fill), s.MinWidth(0), s.MinHeight(height),
			s.Align(s.Center), s.Gap(8), s.Padding(0, 12), s.Cursor(s.CursorPointer),
			s.TextColor(func() s.Color { return palette().Text }))
	secondaryChrome(trigger, func() float32 { return height() / 2 })
	trigger.Children(func() {
		ui.Text(value).Style(s.Grow(1), s.MinWidth(0), s.FontSize(font), s.FontWeight(500),
			s.SingleLine(true), s.Ellipsis("…"))
		chevronStyle := s.Of(s.Width(iconSize), s.Height(iconSize), s.Shrink(0))
		if opts.Chevron != nil {
			ui.Icon(opts.Chevron).Style(chevronStyle).AccessHidden(true)
		} else {
			Icon("chevron.up.chevron.down", defaultChevron, chevronSize, s.Palette.TextMuted).Style(chevronStyle).AccessHidden(true)
		}
	})
	sel.Popup(func(panel ui.Element) {
		panel.Label(opts.Label).Style(s.Radius(12), s.Padding(4), s.Gap(1), s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				p := palette()
				bg := s.RGB(252, 252, 253)
				if p.Dark {
					bg = s.RGB(40, 42, 48)
				}
				return s.Of(s.Background(bg), s.BorderColor(p.PanelRim),
					s.Shadow(s.BoxShadow{Y: 7, Blur: 18, Color: s.RGBA(0, 0, 0, .25)}))
			}))
		for i, label := range opts.Options {
			item := sel.Item(i).Label(label).FocusRing(false).
				Style(s.MinHeight(height), s.Padding(0, 8), s.Align(s.Center), s.Gap(8),
					s.MinWidth(0), s.Radius(8), s.Dynamic(func() s.Attr {
						p := palette()
						accent := menuAccent(p.Accent)
						return s.Of(s.TextColor(p.Text),
							s.Focused(s.Background(accent), s.TextColor(s.RGB(255, 255, 255))))
					}))
			item.Children(func() {
				ui.Text(label).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.FontSize(font),
					s.SingleLine(true), s.Ellipsis("…"))
				icon := ui.Icon(opts.Check).Style(s.Width(iconSize), s.Height(iconSize), s.Shrink(0)).
					AccessHidden(true)
				icon.Style(s.When(func() bool { return selected.Get() != i }, s.Opacity(0)))
			})
		}
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6, MatchWidth: true})
	return trigger
}

// A white label and checkmark need 4.5:1 against the fill even for bright accents.
func menuAccent(color s.Color) s.Color {
	linear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	ink := s.RGB(color.R, color.G, color.B)
	for .2126*linear(ink.R)+.7152*linear(ink.G)+.0722*linear(ink.B) > (1.05/4.5)-.05 {
		ink = ink.Mix(s.RGB(0, 0, 0), .10)
	}
	return ink
}
