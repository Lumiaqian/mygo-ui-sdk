package tahoe

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

// PanelEnter animates a panel when it mounts.
func PanelEnter(el ui.Element) ui.Element {
	return el.Style(ui.Animate(&ui.Transition{Animation: SpringPanel()}),
		s.Enter(s.Scale(.975), s.Y(6), s.Opacity(0)))
}
