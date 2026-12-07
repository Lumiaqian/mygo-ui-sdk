package tahoe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeaderAlign is the title alignment within a content window.
type HeaderAlign uint8

const (
	HeaderCenter HeaderAlign = iota
	HeaderLeading
)

type HeaderOptions struct {
	Align HeaderAlign
	Icon  *ui.SVG
	Title string
	Right func()
}

// PanelHeader draws a centered, draggable title bar under native window controls.
func PanelHeader(icon *ui.SVG, title string, right func()) ui.Element {
	return PanelHeaderWith(HeaderOptions{Icon: icon, Title: title, Right: right})
}

// PanelHeaderWith reserves native button insets and the right-side content.
// When the full title cannot fit symmetrically, it leads and can ellipsize.
func PanelHeaderWith(opts HeaderOptions) ui.Element {
	const margin, gap = float32(18), float32(8)
	c := ui.Current()
	palette := paletteReader()
	bar := c.TitleBar()
	fontSize, lineHeight, iconSize := textSize(13.5), textSize(48), textSize(15)
	left := func() float32 {
		if inset := bar.Get().Left; inset > 0 {
			return max(margin, inset+12)
		}
		return margin
	}
	right := func() float32 { return max(margin, bar.Get().Right) }
	header := ui.Row().DragWindow().Style(s.Width(s.Fill), s.Shrink(0),
		s.Height(func() float32 { return max(lineHeight(), bar.Get().Height) }), s.ZIndex(2))
	width := header.Size()
	header.Children(func() {
		title := ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0),
			s.Align(s.Center), s.Gap(gap), s.MinWidth(0))
		title.Children(func() {
			if opts.Icon != nil {
				ui.Icon(opts.Icon).AccessHidden(true).Style(s.FontSize(iconSize), s.Shrink(0),
					s.TextColor(func() s.Color { return palette().Accent }))
			}
			ui.Text(opts.Title).Style(s.FontSize(fontSize), s.FontWeight(600), s.Shrink(1), s.MinWidth(0),
				s.SingleLine(true), s.Ellipsis("…"), s.TextColor(func() s.Color { return palette().Text }))
		})

		var rightWidth ui.Reader[ui.Size]
		if opts.Right != nil {
			accessory := ui.Row().Style(s.Position(s.Absolute), s.Width(s.Auto), s.Right(right),
				s.Top(0), s.Bottom(0), s.Align(s.Center), s.Gap(gap),
				s.MaxWidth(func() float32 { return max(0, width.Get().Width-left()-right()) })).
				Children(opts.Right)
			rightWidth = accessory.Size()
		}
		type titleLayout struct {
			leading, trailing float32
			center            bool
		}
		layout := ui.NewMemo(func() titleLayout {
			l, r := left(), right()
			if rightWidth != nil {
				r += rightWidth.Get().Width + gap
			}
			w := width.Get().Width
			sym := max(l, r)
			natural := c.ShapeText(opts.Title, s.Of(s.FontSize(fontSize()), s.FontWeight(600)), 0).Width
			if opts.Icon != nil {
				natural += iconSize() + gap
			}
			if opts.Align == HeaderCenter && natural <= w-2*sym {
				return titleLayout{sym, sym, true}
			}
			return titleLayout{l, r, false}
		})
		title.Style(s.Left(func() float32 { return layout.Get().leading }),
			s.Right(func() float32 { return layout.Get().trailing }),
			s.Dynamic(func() s.Attr {
				if layout.Get().center {
					return s.Justify(s.Center)
				}
				return s.Justify(s.Start)
			}))
	})
	return header
}

// HandleWindowShortcuts registers the conventional close commands.
func HandleWindowShortcuts(closeWindow func()) {
	if closeWindow != nil {
		ui.Shortcut(0, ui.KeyEscape, closeWindow)
		ui.Shortcut(ui.Cmd, ui.KeyW, closeWindow)
	}
}
