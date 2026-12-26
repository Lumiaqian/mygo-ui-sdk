package tahoe

import (
	"math"

	"github.com/Lumiaqian/mygo-ui-sdk/behaviors"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Switch(key string, on *ui.Signal[bool], label string) ui.Element {
	return SwitchWithContent(key, on, label, nil)
}

// SwitchWithContent keeps the accessible label and the whole row's switch
// behavior while letting callers draw a custom leading icon or subtitle.
// The content should be non-interactive. Nil uses the standard text label.
func SwitchWithContent(key string, on *ui.Signal[bool], label string, content func()) ui.Element {
	palette := paletteReader()
	prefs := ui.Current().Preferences
	const travel = float32(22)
	var initial float32
	if on != nil && on.Peek() {
		initial = travel
	}
	x := ui.NewAnimated(initial, ui.Smooth)
	track := behaviors.SwitchTrack(on, behaviors.SwitchTrackOptions{Label: label, Max: travel, DragOrigin: x.Peek})
	pressed := ui.NewSignal(false)
	row := track.Switch.Key(key).OnPress(pressed.Set).
		Style(s.Align(s.Center), s.Gap(12), s.MinWidth(0), s.Cursor(s.CursorPointer))
	followLens(x, track.Target, func() bool { d := track.Drag.Get(); return d.Active && d.WasDrag })
	swell := lensSwell(pressed, x, track.Target, prefs)
	row.Children(func() {
		if content != nil {
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(10)).Children(content)
		} else {
			ui.Text(label).Style(s.FontSize(textSize(12.5)), s.Grow(1), s.Basis(0), s.MinWidth(0),
				s.TextColor(func() s.Color { return palette().Text }))
		}
		box := ui.Box().Style(s.Width(48), s.Height(26), s.Radius(13), s.Shrink(0),
			s.Background(func() s.Color {
				p := palette()
				base := ContentColor(p.Dark).Mix(p.Text, .16)
				return base.MixOklab(p.Accent, min(1, max(0, x.Get()/travel)))
			}),
			s.Dynamic(func() s.Attr {
				if prefs().HighContrast {
					return s.Of(s.BorderWidth(1), s.BorderColor(palette().Text))
				}
				return s.Attr{}
			}))
		box.Children(func() {
			w := func() float32 { return 20 + 8*swell.Get() }
			lens := ui.Box().Key("switch-lens").PassThrough(true).Style(s.Position(s.Absolute), s.Radius(999),
				s.Left(func() float32 { return 3 + min(travel, max(0, x.Get())) - 4*swell.Get() }),
				s.Top(func() float32 { return 3 - 4*swell.Get() }), s.Width(w), s.Height(w))
			styleLens(lens, swell, func() s.Color { return s.RGB(255, 255, 255) })
		})
	})
	return row
}

// During a drag the lens follows the pointer without lag. Jump at every
// drag step so the release spring starts at the last displayed position.
func followLens(x *ui.Animated, target func() float32, dragging func() bool) {
	type motion struct {
		target float32
		drag   bool
	}
	ui.Watch(func() motion { return motion{target(), dragging()} }, func(next, _ motion) {
		if next.drag {
			x.Jump(next.target)
			return
		}
		x.Set(next.target)
	})
}

func lensSwell(pressed *ui.Signal[bool], x *ui.Animated, target func() float32, prefs func() ui.Preferences) *ui.Animated {
	return ui.Spring(func() float32 {
		pr := prefs()
		if !pr.ReduceTransparency && !pr.ReduceMotion && (pressed.Get() || math.Abs(float64(x.Get()-target())) > .3) {
			return 1
		}
		return 0
	})
}

func styleLens(lens ui.Element, swell *ui.Animated, solid func() s.Color) {
	palette := paletteReader()
	prefs := ui.Current().Preferences
	lens.Style(s.Background(func() s.Color {
		if swell.Get() < .01 || prefs().ReduceTransparency {
			return solid()
		}
		return s.Transparent
	}), s.BorderWidth(1), s.BorderColor(func() s.Color {
		p := palette()
		if prefs().HighContrast {
			return p.Text
		}
		return p.InputBorder
	}), s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, .15)})).
		MaterialFunc(func() ui.Material {
			amount := swell.Get()
			if amount < .01 || prefs().ReduceTransparency {
				return nil
			}
			return glass.Glass{Style: glass.Clear, Tint: solid().Alpha(.85 - .6*min(1, amount))}
		})
}
