package behaviors

import "github.com/egoist/mygo/ui"

// SegmentedTrackOptions configures a single-focus continuous segmented track.
type SegmentedTrackOptions struct {
	Label         string
	Labels        []string
	SegmentWidth  float32
	Padding       float32
	Disabled      bool
	DragThreshold float32
}

// SegmentedTrackResult exposes the focusable track and its lens position.
type SegmentedTrackResult struct {
	Track  ui.Element
	Drag   ui.Reader[TrackDragResult]
	Target func() float32
}

// SegmentedTrack supports pointer taps, drag-to-snap, directional keys and
// Home/End. It exposes the group's name and current option as its value.
func SegmentedTrack(selected *ui.Signal[int], opts SegmentedTrackOptions) SegmentedTrackResult {
	n := len(opts.Labels)
	if n == 0 {
		return SegmentedTrackResult{Track: ui.Row(), Drag: ui.NewSignal(TrackDragResult{}), Target: func() float32 { return 0 }}
	}
	if selected == nil {
		selected = ui.NewSignal(0)
	}
	c := ui.Current()
	current := func() int { return clampInt(selected.Get(), 0, n-1) }
	visualIndex := func(i int) int {
		if c.Direction() == ui.RightToLeft {
			return n - 1 - i
		}
		return i
	}
	rest := func() float32 { return float32(visualIndex(current())) * opts.SegmentWidth }
	track := ui.ButtonBase().Label(opts.Label).
		Value(func() string { return opts.Labels[current()] }).
		Orientation(ui.Horizontal).Disabled(opts.Disabled)
	set := func(i int) {
		next := clampInt(i, 0, n-1)
		if selected.Peek() != next {
			selected.Set(next)
			track.SetChanged()
		}
	}
	var activation pointerActivation
	drag := TrackDrag(track, func() float32 { return ui.Untrack(rest) }, TrackDragOptions{
		Max: float32(n-1) * opts.SegmentWidth, OriginOffset: opts.Padding, Threshold: opts.DragThreshold,
	}, func(d TrackDragResult) {
		if opts.SegmentWidth <= 0 {
			return
		}
		activation.suppress()
		i := int(d.Origin / opts.SegmentWidth)
		if d.WasDrag {
			i = int(d.Pos/opts.SegmentWidth + 0.5)
		}
		set(visualIndex(clampInt(i, 0, n-1)))
	})
	track.OnClick(func() {
		if activation.take() {
			set((selected.Peek() + 1 + n) % n)
		}
	}).OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyRight:
			set(visualIndex(clampInt(visualIndex(selected.Peek())+1, 0, n-1)))
		case ui.KeyLeft:
			set(visualIndex(clampInt(visualIndex(selected.Peek())-1, 0, n-1)))
		case ui.KeyHome:
			set(0)
		case ui.KeyEnd:
			set(n - 1)
		default:
			return false
		}
		return true
	})
	return SegmentedTrackResult{Track: track, Drag: drag, Target: func() float32 {
		if d := drag.Get(); d.Active && d.WasDrag {
			return d.Pos
		}
		return rest()
	}}
}

// SegmentedGroupOptions configures a discrete accessible segmented control.
type SegmentedGroupOptions struct {
	Label    string
	Labels   []string
	Disabled bool
}

// SegmentedGroupParts wraps the MyGo group and its ordered segment builder.
type SegmentedGroupParts struct {
	Track  ui.Element
	parts  *ui.SegmentedParts
	labels []string
	index  int
}

// SegmentedGroup preserves native group semantics and directional navigation.
// Call Segment once for each label, in order, inside Track.Children.
func SegmentedGroup(selected *ui.Signal[int], opts SegmentedGroupOptions) *SegmentedGroupParts {
	if selected == nil {
		selected = ui.NewSignal(0)
	}
	parts := ui.SegmentedBase(selected)
	parts.Group.Label(opts.Label).Disabled(opts.Disabled)
	return &SegmentedGroupParts{Track: parts.Group, parts: parts, labels: opts.Labels}
}

// Segment renders the next accessible segment.
func (g *SegmentedGroupParts) Segment() ui.Element {
	i := g.index
	g.index++
	return g.parts.Segment().Label(g.labels[i])
}

func clampInt(v, lo, hi int) int { return min(max(v, lo), hi) }
