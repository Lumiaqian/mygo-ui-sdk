package tahoe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SettingsSection adds an optional heading and a card with inside dividers.
func SettingsSection(title string, rows ...func()) ui.Element {
	palette := paletteReader()
	return ui.Column().Style(s.Width(s.Fill), s.Gap(7), s.Shrink(0)).Children(func() {
		if title != "" {
			ui.Text(title).Role(ui.RoleHeading).
				Style(s.FontSize(textSize(13)), s.FontWeight(600),
					s.TextColor(func() s.Color { return palette().Text }))
		}
		card := Card(ui.Column()).Style(s.Padding(3, 14), s.Gap(1))
		ui.Watch(func() s.Color { return palette().Divider }, func(color, _ s.Color) {
			card.Dividers(s.Rule{Width: 1, Color: color})
		})
		card.Children(func() {
			for _, row := range rows {
				if row != nil {
					// Each callback is one row even if it builds more than one element.
					ui.Column().Children(row)
				}
			}
		})
	})
}

type FormRowOptions struct {
	Label, Description string
	Control            func()
}

// FormRow arranges a label and its control across the row, stacking them
// in compact layouts while keeping the same mounted control and focus.
func FormRow(opts FormRowOptions) ui.Element {
	palette := paletteReader()
	minInline := textSize(290)
	row := ui.Row().Style(s.Width(s.Fill), s.Padding(9, 0), s.MinWidth(0), s.Gap(10))
	layout := row.Size()
	stacked := func() bool { return layout.Get().Width < minInline() }
	row.Style(s.Dynamic(func() s.Attr {
		if stacked() {
			return s.Of(s.Direction(s.Vertical), s.Align(s.Stretch))
		}
		return s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	})).Children(func() {
		ui.Column().Style(s.Gap(3), s.MinWidth(0), s.Dynamic(func() s.Attr {
			if stacked() {
				return s.Width(s.Fill)
			}
			return s.Of(s.Grow(1), s.Basis(0))
		})).Children(func() {
			ui.Text(opts.Label).Style(s.FontSize(textSize(12.5)), s.FontWeight(500),
				s.TextColor(func() s.Color { return palette().Text }))
			if opts.Description != "" {
				ui.Text(opts.Description).Style(s.FontSize(textSize(11.5)),
					s.TextColor(func() s.Color { return palette().TextSecondary }))
			}
		})
		if opts.Control != nil {
			control := ui.Row().Style(s.MinWidth(0), s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					if stacked() {
						return s.Of(s.Width(s.Fill), s.Justify(s.Start))
					}
					// Leave room for the label to wrap at large text scales.
					// Right-align the control even when it uses less than half the row.
					return s.Of(s.Width(s.Percent(55)), s.Justify(s.End))
				}))
			control.Children(opts.Control)
		}
	})
	return row
}

// ScrollBody fills the remaining column height. Its content has an 18-point
// side gutter and 16 points of bottom room. The divider stays below the viewport.
func ScrollBody(content func()) ui.Element {
	body := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0))
	body.Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0)).
			ScrollbarInsets(s.Pad(4, 4, 4, 0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 18, 16), s.Gap(12), s.Shrink(0)).Children(content)
		})
		Hairline()
	})
	return body
}
