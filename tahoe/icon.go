package tahoe

import (
	"github.com/egoist/mygo/plugins/sfsymbols"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icon uses a native SF Symbol when available, with a caller-supplied SVG fallback.
func Icon(name string, fallback *ui.SVG, size float32, color s.Color) ui.Element {
	if CurrentConfig().SVGOnly {
		el := ui.Box().Style(s.Width(size), s.Height(size), s.Shrink(0)).Role(ui.RoleImage).Label(name)
		if fallback != nil {
			el.Draw(func(p *ui.Painter, r ui.Rect) { p.Icon(fallback, r, color) })
		}
		return el
	}
	// Symbol reads the theme's default font size, which Size overrides immediately.
	symbol := ui.Untrack(func() sfsymbols.SymbolElement { return sfsymbols.Symbol(name) })
	return symbol.Size(size).Color(color).Fallback(fallback).Element
}
