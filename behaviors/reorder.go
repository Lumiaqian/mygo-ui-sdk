package behaviors

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// ReorderList attaches app-local row drags to one rendered list. Build a new
// list when its items change. Keep the input immutable until the next render.
type ReorderList[T any] struct {
	items  []T
	change func([]T)
}

// Reorder creates a drag group for items and sends moves to change.
func Reorder[T any](items []T, change func([]T)) *ReorderList[T] {
	return &ReorderList[T]{items: items, change: change}
}

type rowDrag[T any] struct {
	list *ReorderList[T]
	from int
}

// Bind accepts drops on the whole row. Pass row as handle to drag anywhere,
// or supply a separate handle when a row contains interactive controls.
func (r *ReorderList[T]) Bind(index int, row, handle ui.Element) {
	if r.change == nil || index < 0 || index >= len(r.items) {
		return
	}
	handle.Drag(rowDrag[T]{r, index})
	row.OnDrop(func(d rowDrag[T], _ ui.Point) {
		if d.list == r {
			r.Move(d.from, index)
		}
	})
}

// Move sends a reordered copy to the handler. The destination is the item's
// final index. Use this same action for accessible move-up and move-down buttons.
func (r *ReorderList[T]) Move(from, to int) {
	if r.change == nil || from == to || min(from, to) < 0 || max(from, to) >= len(r.items) {
		return
	}
	next := slices.Clone(r.items)
	value := next[from]
	next = slices.Delete(next, from, from+1)
	r.change(slices.Insert(next, to, value))
}
