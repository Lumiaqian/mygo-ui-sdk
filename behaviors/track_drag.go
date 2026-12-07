package behaviors

import (
	"math"

	"github.com/egoist/mygo/ui"
)

const defaultDragThreshold = float32(3)

// TrackDragOptions configures one-dimensional pointer tracking. Bounds, when
// supplied, overrides Min and Max for a track whose size changes.
type TrackDragOptions struct {
	Min, Max     float32
	OriginOffset float32
	Threshold    float32
	Bounds       func() (min, max float32)
}

// TrackDragResult describes the current press or the release delivered to OnEnd.
type TrackDragResult struct {
	Active, WasDrag bool
	Pos, StartPos   float32
	Origin, Moved   float32
}

// TrackDrag follows a primary pointer press on el, using window coordinates
// so the position stays continuous even if the pressed element moves. A
// canceled pointer clears the gesture without calling onEnd.
func TrackDrag(el ui.Element, rest func() float32, opts TrackDragOptions, onEnd func(TrackDragResult)) ui.Reader[TrackDragResult] {
	drag := ui.NewSignal(TrackDragResult{})
	el.OnPointer(trackPointer(drag, rest, opts, onEnd))
	return drag
}

func trackPointer(drag *ui.Signal[TrackDragResult], rest func() float32, opts TrackDragOptions, onEnd func(TrackDragResult)) func(ui.PointerEvent) {
	threshold := opts.Threshold
	if threshold <= 0 {
		threshold = defaultDragThreshold
	}
	bounds := opts.Bounds
	if bounds == nil {
		bounds = func() (float32, float32) { return opts.Min, opts.Max }
	}
	var last float32
	return func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		d := drag.Peek()
		switch ev.Kind {
		case ui.PointerPress:
			last = ev.Window.X
			lo, hi := bounds()
			pos := rest()
			drag.Set(TrackDragResult{Active: true, Pos: clampf(pos, lo, hi), StartPos: pos, Origin: ev.X - opts.OriginOffset})
		case ui.PointerMove:
			if !d.Active {
				return
			}
			lo, hi := bounds()
			dx := ev.Window.X - last
			d.Moved += absf(dx)
			last = ev.Window.X
			d.Pos = clampf(d.Pos+dx, lo, hi)
			d.WasDrag = d.Moved > threshold
			drag.Set(d)
		case ui.PointerRelease:
			if !d.Active {
				return
			}
			// MyGo delivers the final movement as PointerMove. Snap from
			// the last displayed position even if the release point is outside.
			d.Active = false
			if onEnd != nil {
				onEnd(d)
			}
			drag.Set(d)
		case ui.PointerCancel:
			drag.Set(TrackDragResult{})
		}
	}
}

// SwitchTrackOptions configures a draggable headless switch.
type SwitchTrackOptions struct {
	Label         string
	Min, Max      float32
	Disabled      bool
	DragThreshold float32
	// DragOrigin optionally gives the current displayed knob position.
	DragOrigin func() float32
}

// SwitchTrackResult holds the switch and the position followed by its knob.
type SwitchTrackResult struct {
	Switch ui.Element
	Drag   ui.Reader[TrackDragResult]
	Target func() float32
}

// SwitchTrack preserves SwitchBase focus and switch semantics, with click,
// keyboard and drag-to-side activation.
func SwitchTrack(on *ui.Signal[bool], opts SwitchTrackOptions) SwitchTrackResult {
	if on == nil {
		on = ui.NewSignal(false)
	}
	sw := ui.SwitchBase(on).Label(opts.Label).Disabled(opts.Disabled)
	side := func() float32 {
		if on.Get() {
			return opts.Max
		}
		return opts.Min
	}
	set := func(next bool) {
		if on.Peek() != next {
			on.Set(next)
			sw.SetChanged()
		}
	}
	origin := opts.DragOrigin
	if origin == nil {
		origin = func() float32 { return ui.Untrack(side) }
	}
	var activation pointerActivation
	drag := TrackDrag(sw, origin, TrackDragOptions{
		Min: opts.Min, Max: opts.Max, Threshold: opts.DragThreshold,
	}, func(d TrackDragResult) {
		if d.WasDrag {
			activation.suppress()
			set(d.Pos > (opts.Min+opts.Max)*0.5)
		}
	})
	sw.OnClick(func() {
		if activation.take() {
			set(!on.Peek())
		}
	})
	return SwitchTrackResult{Switch: sw, Drag: drag, Target: func() float32 {
		if d := drag.Get(); d.Active && d.WasDrag {
			return d.Pos
		}
		return side()
	}}
}

// MyGo can emit OnClick immediately after OnPointer delivers a drag release
// inside the starting element. Suppress just that dispatch, including an
// outside release that emits no click.
type pointerActivation struct{ skip bool }

func (a *pointerActivation) suppress() {
	a.skip = true
	ui.Current().After(0, func() { a.skip = false })
}

func (a *pointerActivation) take() bool {
	ok := !a.skip
	a.skip = false
	return ok
}

func clampf(v, lo, hi float32) float32 { return min(max(v, lo), hi) }
func absf(v float32) float32           { return float32(math.Abs(float64(v))) }
