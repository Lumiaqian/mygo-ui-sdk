package behaviors_test

import (
	"slices"
	"testing"

	"github.com/Lumiaqian/mygo-ui-sdk/behaviors"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestReorderDragAndButtons(t *testing.T) {
	input := []string{"A", "B", "C"}
	var changes [][]string
	v := ui.NewTester(func() {
		ui.Column().Style(s.Width(180)).Children(func() {
			group := behaviors.Reorder(input, func(next []string) { changes = append(changes, next) })
			for i, name := range input {
				row := ui.Button(name).Style(s.Width(140), s.Height(40))
				group.Bind(i, row, row)
			}
			other := behaviors.Reorder([]string{"D"}, func([]string) { t.Error("cross-list drop") })
			row := ui.Button("D").Style(s.Width(140), s.Height(40))
			other.Bind(0, row, row)
			ui.Button("First").OnClick(func() { group.Move(2, 0) })
		})
	}, 200, 270)
	center := func(name string) ui.Point {
		n, ok := v.AccessNamed(name)
		if !ok {
			t.Fatal(name)
		}
		b := n.Bounds
		return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	}
	for _, target := range []string{"D", "C"} {
		v.Press(center("A"), 0)
		v.MoveTo(center("B"))
		v.MoveTo(center(target))
		v.Release(center(target))
	}
	if err := v.Click("First"); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 || !slices.Equal(changes[0], []string{"B", "C", "A"}) || !slices.Equal(changes[1], []string{"C", "A", "B"}) || !slices.Equal(input, []string{"A", "B", "C"}) {
		t.Fatal(input, changes)
	}
}
