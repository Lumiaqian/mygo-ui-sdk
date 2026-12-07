package behaviors

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTrackDragReleaseKeepsLastDisplayedPosition(t *testing.T) {
	drag := ui.NewSignal(TrackDragResult{})
	var ended []TrackDragResult
	pointer := trackPointer(drag, func() float32 { return 20 }, TrackDragOptions{Max: 100},
		func(result TrackDragResult) { ended = append(ended, result) })
	pointer(ui.PointerEvent{Kind: ui.PointerPress, Window: ui.Point{X: 50, Y: 10}})
	pointer(ui.PointerEvent{Kind: ui.PointerMove, Window: ui.Point{X: 105, Y: 10}})
	pointer(ui.PointerEvent{Kind: ui.PointerRelease, Window: ui.Point{X: -1, Y: -1}})
	pointer(ui.PointerEvent{Kind: ui.PointerRelease, Window: ui.Point{X: 105, Y: 10}})
	if len(ended) != 1 || ended[0].Pos != 75 || !ended[0].WasDrag || drag.Peek().Active {
		t.Fatalf("expected one snap from the displayed position: release=%+v state=%+v", ended, drag.Peek())
	}
}
