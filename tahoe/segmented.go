package tahoe

import (
	"math"

	"github.com/Lumiaqian/mygo-ui-sdk/behaviors"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SegmentedOptions separates retained identity from the localized group name.
// MaxWidth is an optional cap in points. FillWidth uses the available parent
// width up to that cap. Labels are presented in logical order.
type SegmentedOptions struct {
	Key, Label string
	Labels     []string
	Compact    bool
	MaxWidth   float32
	FillWidth  bool
	// AccentSelection uses the scoped accent and its contrasting text for the active segment.
	AccentSelection bool
}

func Segmented(key string, selected *ui.Signal[int], labels []string) ui.Element {
	return SegmentedControl(selected, SegmentedOptions{Key: key, Label: key, Labels: labels})
}

func CompactSegmented(key string, selected *ui.Signal[int], labels []string) ui.Element {
	return SegmentedControl(selected, SegmentedOptions{Key: key, Label: key, Labels: labels, Compact: true})
}

const (
	segmentInset   = float32(3)
	segmentBorder  = float32(1)
	segmentPadding = segmentInset - segmentBorder
)

type segmentSlot struct{ x, width float32 }

func (slot segmentSlot) center() float32 { return slot.x + slot.width/2 }

// segmentSlots compresses equal-width segments' padding first. If that
// cannot fit the labels, distribute by intrinsic width before ellipsizing.
func segmentSlots(width, padding float32, textWidths []float32, rtl bool) []segmentSlot {
	count := float32(len(textWidths))
	inner := max(0, width-2*segmentInset)
	equal := inner / count
	var longest, total float32
	for _, w := range textWidths {
		longest = max(longest, w)
		total += w
	}
	const minPadding = float32(6)
	padding = max(minPadding, min(padding, (equal-longest)/2))
	proportional := equal < longest+2*padding
	slots := make([]segmentSlot, len(textWidths))
	var x float32
	for physical := range slots {
		i := physical
		if rtl {
			i = len(slots) - 1 - physical
		}
		w := equal
		if proportional {
			base := min(equal, 2*minPadding)
			if total > 0 {
				w = base + (inner-count*base)*textWidths[i]/total
			}
		}
		slots[physical] = segmentSlot{x: x, width: w}
		x += w
	}
	return slots
}

// SegmentedControl is a segmented radio group with a continuous sliding lens.
func SegmentedControl(selected *ui.Signal[int], opts SegmentedOptions) ui.Element {
	n := len(opts.Labels)
	if n == 0 {
		return ui.Element{}
	}
	if selected == nil {
		selected = ui.NewSignal(0)
	}
	if opts.Label == "" {
		opts.Label = opts.Key
	}
	c := ui.Current()
	palette := paletteReader()
	h, fs, pad := textSize(24), textSize(11.5), textSize(11)
	if opts.Compact {
		h, fs, pad = textSize(22), textSize(11), textSize(9)
	}
	widths := ui.NewMemoFunc(func() []float32 {
		result := make([]float32, n)
		for i, label := range opts.Labels {
			w := c.ShapeText(label, s.Of(s.FontSize(fs()*1.08), s.FontWeight(600)), 0).Width
			result[i] = float32(math.Ceil(float64(w)))
		}
		return result
	}, nil)

	group := behaviors.SegmentedGroup(selected, behaviors.SegmentedGroupOptions{Label: opts.Label, Labels: opts.Labels})
	track := group.Track.Key(opts.Key)
	intrinsicWidthPx := func() float32 {
		maxText := float32(0)
		for _, w := range widths.Get() {
			maxText = max(maxText, w)
		}
		width := 2*segmentInset + float32(n)*(maxText+2*pad())
		if opts.MaxWidth > 0 {
			width = min(width, opts.MaxWidth)
		}
		return width
	}
	track.Style(s.MinWidth(0), s.MaxWidth(s.Fill), s.AlignSelf(s.Start), s.Width(intrinsicWidthPx),
		s.Height(func() float32 { return h() + 2*segmentInset }),
		s.Padding(segmentPadding), s.Align(s.Center), s.Radius(999), s.Shrink(1),
		s.Background(func() s.Color { p := palette(); return ContentColor(p.Dark).Mix(p.Text, .08) }),
		s.BorderWidth(segmentBorder), s.BorderColor(func() s.Color {
			p := palette()
			if c.Preferences().HighContrast {
				return p.Text
			}
			return p.InputBorder
		}))
	if opts.FillWidth {
		track.Style(s.Width(s.Fill))
		if opts.MaxWidth > 0 {
			track.Style(s.MaxWidth(opts.MaxWidth))
		}
	}
	size := track.Size()
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	visual := func(i int) int {
		if rtl() {
			return n - 1 - i
		}
		return i
	}
	layoutWidth := func() float32 {
		if w := size.Get().Width; w > 0 {
			return w
		}
		return intrinsicWidthPx()
	}
	geometry := ui.NewMemoFunc(func() []segmentSlot {
		return segmentSlots(layoutWidth(), pad(), widths.Get(), rtl())
	}, nil)
	index := func() int { return min(max(selected.Get(), 0), n-1) }
	rest := func() float32 { return geometry.Get()[visual(index())].center() }
	dragged := ui.NewSignal(false)
	dragX := ui.NewSignal(float32(0))
	pressed := ui.NewSignal(false)
	target := func() float32 {
		if dragged.Get() {
			return dragX.Get()
		}
		return rest()
	}
	x := ui.NewAnimated(ui.Untrack(rest), ui.Smooth)
	followLens(x, target, dragged.Get)
	// The first measured width replaces the seed geometry, not a selection.
	measured := false
	ui.Watch(func() bool { return size.Get().Width > 0 }, func(hasWidth, _ bool) {
		if hasWidth && !measured {
			measured = true
			x.Jump(rest())
		}
	})
	swell := lensSwell(pressed, x, target, c.Preferences)
	shown := func() float32 {
		slots := geometry.Get()
		return min(max(slots[0].center(), x.Get()), slots[n-1].center())
	}
	lensLength := func(points float32) s.Length {
		if size.Get().Width > 0 {
			return s.Px(points)
		}
		return s.Percent(100 * points / max(1, layoutWidth()-2*segmentInset))
	}
	track.Children(func() {
		// Before measurement, flex fits the seed slots to the track.
		// Use the same proportions for the lens in a track-sized overlay.
		ui.Box().PassThrough(true).Style(s.Position(s.Absolute),
			s.Left(segmentPadding), s.Right(segmentPadding), s.Top(0), s.Bottom(0)).Children(func() {
			lens := ui.Box().Key("segment-lens").PassThrough(true).Style(s.Attach(s.AnchorLeft, s.AnchorCenter),
				s.Left(func() s.Length { return lensLength(shown()) }), s.Radius(999),
				s.Width(func() s.Length { return lensLength(lensWidth(geometry.Get(), shown()) + 4*swell.Get()) }),
				s.Height(func() float32 { return h() + 4*swell.Get() }))
			styleLens(lens, swell, func() s.Color {
				if opts.AccentSelection {
					return palette().Accent
				}
				if palette().Dark {
					return s.RGB(96, 98, 105)
				}
				return s.RGB(255, 255, 255)
			})
		})
		items := make([]ui.Element, n)
		for i, label := range opts.Labels {
			slot := func() segmentSlot { return geometry.Get()[visual(i)] }
			item := group.Segment().FocusRingOffset(0).Style(s.Width(func() float32 { return slot().width }), s.Height(h), s.Radius(999),
				s.MinWidth(0), s.Shrink(1), s.Grow(func() float32 {
					if size.Get().Width > 0 {
						return 0
					}
					return slot().width
				}), s.Align(s.Center), s.Justify(s.Center), s.ZIndex(1))
			items[i] = item
			set := func(next int) {
				if selected.Peek() != next {
					selected.Set(next)
					track.SetChanged()
				}
			}
			skipClick := false
			item.OnClick(func() {
				if !skipClick {
					set(i)
				}
				skipClick = false
			})
			drag := behaviors.TrackDrag(item, func() float32 { return ui.Untrack(shown) }, behaviors.TrackDragOptions{
				Bounds: func() (float32, float32) {
					slots := geometry.Peek()
					return slots[0].center(), slots[n-1].center()
				},
			}, func(result behaviors.TrackDragResult) {
				if result.WasDrag {
					// Snap from the displayed position without flinging past the selected segment.
					x.Stop()
					skipClick = true
					c.After(0, func() { skipClick = false })
					next := ui.Untrack(func() int { return visual(nearestSlot(geometry.Peek(), result.Pos)) })
					set(next)
					items[next].Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
			ui.Watch(drag.Get, func(value, last behaviors.TrackDragResult) {
				if value.Active || last.Active {
					pressed.Set(value.Active)
					dragX.Set(value.Pos)
					dragged.Set(value.Active && value.WasDrag)
				}
			})
			item.Children(func() {
				ui.Text(label).Style(s.FontSize(func() float32 {
					g := slot()
					distance := float32(math.Abs(float64(g.center()-shown()))) / max(1, g.width)
					return fs() * (1 + .08*swell.Get()*max(0, 1-distance))
				}), s.FontWeight(600), s.MinWidth(0), s.MaxWidth(s.Fill),
					s.SingleLine(true), s.Ellipsis("…"),
					s.TextColor(func() s.Color {
						if opts.AccentSelection && nearestSlot(geometry.Get(), shown()) == visual(i) {
							return segmentInk(palette().Accent)
						}
						return palette().Text
					}))
			})
		}
	})
	return track
}

// segmentInk picks the higher-contrast of black and white using the
// accent's relative luminance. Their contrast ratios meet at sqrt(.0525)-.05.
func segmentInk(accent s.Color) s.Color {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	if .2126*linear(accent.R)+.7152*linear(accent.G)+.0722*linear(accent.B) > math.Sqrt(.0525)-.05 {
		return s.RGB(0, 0, 0)
	}
	return s.RGB(255, 255, 255)
}

func nearestSlot(slots []segmentSlot, x float32) int {
	for i := 1; i < len(slots); i++ {
		if x < (slots[i-1].center()+slots[i].center())/2 {
			return i - 1
		}
	}
	return len(slots) - 1
}

func lensWidth(slots []segmentSlot, x float32) float32 {
	for i := 1; i < len(slots); i++ {
		from, to := slots[i-1], slots[i]
		start, end := from.center(), to.center()
		if x < end && end > start {
			return from.width + (to.width-from.width)*(x-start)/(end-start)
		}
	}
	return slots[len(slots)-1].width
}
