package tahoe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GroupedListOptions controls the surface around arbitrary settings rows.
// Insets are logical, so an icon gutter stays on the leading edge in RTL.
type GroupedListOptions struct {
	Title, Footer                          string
	HeadingInset, DividerStart, DividerEnd float32
	Surface, Heading                       s.Attr
}

// GroupedList draws a heading and one continuous surface. Row callbacks
// may emit multiple controls. A nil row adds neither space nor a separator.
func GroupedList(opts GroupedListOptions, rows ...func()) ui.Element {
	c := ui.Current()
	palette := paletteReader()
	return ui.Column().Style(s.Width(s.Fill), s.Shrink(0), s.Gap(7)).Children(func() {
		if opts.Title != "" {
			ui.Text(opts.Title).Role(ui.RoleHeading).Style(s.Padding(0, opts.HeadingInset), s.FontSize(textSize(13)), s.FontWeight(600), opts.Heading)
		}
		ui.Column().Style(s.Width(s.Fill), s.Shrink(0), s.Overflow(s.Clip), s.Radius(14), s.Background(func() s.Color { return palette().CardBg }), opts.Surface).Children(func() {
			first := true
			for _, row := range rows {
				if row == nil {
					continue
				}
				if !first {
					ui.Box().AccessHidden(true).Style(s.Height(1), s.Shrink(0), s.Background(func() s.Color { return palette().Divider }), s.Dynamic(func() s.Attr {
						start, end := opts.DividerStart, opts.DividerEnd
						if c.Direction() == ui.RightToLeft {
							start, end = end, start
						}
						return s.Margin(0, end, 0, start)
					}))
				}
				first = false
				ui.Column().Style(s.Width(s.Fill), s.Shrink(0)).Children(row)
			}
		})
		if opts.Footer != "" {
			ui.Text(opts.Footer).Style(s.Padding(0, opts.HeadingInset), s.FontSize(textSize(12)), s.TextColor(func() s.Color { return palette().TextSecondary }))
		}
	})
}
