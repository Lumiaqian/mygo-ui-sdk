package tahoe

import (
	"github.com/egoist/mygo/ui"
	"time"
)

func SpringPop() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: 0.08}}
}
func SpringSnappy() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.08}}
}
func ColorMorph() ui.Animation {
	return ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseInOut, Oklab: true, NonMotion: true}
}

func SpringPanel() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond}}
}
func SpringSmooth() ui.Animation {
	return ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond}}
}

type PanelEnterState struct{ started bool }

func PanelEnter(c *ui.Context, el ui.Element, state *PanelEnterState) ui.Element {
	if c.Preferences().ReduceMotion || state == nil {
		return el
	}
	if !state.started {
		state.started = true
		el.Jump("panel-enter", 0)
	}
	t := el.AnimateTo("panel-enter", 1, SpringPanel())
	sc := 0.975 + 0.025*t
	dy := (1 - t) * 6
	op := min(float32(1), max(float32(0), t))
	return el.Scale(sc, sc).Translate(0, dy).Opacity(op)
}
