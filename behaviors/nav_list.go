package behaviors

import "github.com/egoist/mygo/ui"

// NavListOptions configures a headless side or top navigation list.
type NavListOptions struct {
	Label       string
	Orientation ui.Orientation
	Wrap        bool
	Disabled    bool
}

// NavListParts holds the tab-list container and its selection.
type NavListParts struct {
	Root ui.Element
	sel  *ui.Signal[int]
	tabs []ui.Element
}

// NavList exposes RoleTabList and RoleTab, with directional selection while
// a tab has focus. A text editor inside a tab keeps its editing keys.
func NavList(selected *ui.Signal[int], count int, opts NavListOptions) NavListParts {
	c := ui.Current()
	orient := opts.Orientation
	if orient == 0 {
		orient = ui.Vertical
	}
	if selected == nil {
		selected = ui.NewSignal(0)
	}
	root := orientedContainer(orient).Role(ui.RoleTabList).Orientation(orient).
		Label(opts.Label).Disabled(opts.Disabled)
	parts := NavListParts{Root: root, sel: selected, tabs: make([]ui.Element, max(count, 0))}
	if !opts.Disabled && count > 0 {
		root.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || c.FocusTakesText() {
				return false
			}
			index := clampInt(selected.Peek(), 0, count-1)
			delta := 1
			backward, forward := ui.KeyUp, ui.KeyDown
			if orient == ui.Horizontal {
				backward, forward = ui.KeyLeft, ui.KeyRight
				if c.Direction() == ui.RightToLeft {
					delta = -1
				}
			}
			switch ev.Key {
			case backward:
				index -= delta
			case forward:
				index += delta
			case ui.KeyHome:
				index = 0
			case ui.KeyEnd:
				index = count - 1
			default:
				return false
			}
			if opts.Wrap {
				index = (index + count) % count
			}
			index = clampInt(index, 0, count-1)
			if tab := parts.tabs[index]; tab.Valid() {
				tab.Focus()
			}
			parts.selectIndex(index)
			return true
		})
	}
	return parts
}

// Item makes a focusable tab and binds its selected state.
func (n NavListParts) Item(index int, label string) ui.Element {
	tab := ui.ButtonBase().Role(ui.RoleTab).Label(label).
		AccessSelected(func() bool { return n.sel.Get() == index }).
		OnClick(func() { n.selectIndex(index) })
	if index >= 0 && index < len(n.tabs) {
		n.tabs[index] = tab
	}
	return tab
}

// Selected returns the reactive selection.
func (n NavListParts) Selected() int { return n.sel.Get() }

func (n NavListParts) selectIndex(index int) {
	if n.sel.Peek() != index {
		n.sel.Set(index)
		n.Root.SetChanged()
	}
}
