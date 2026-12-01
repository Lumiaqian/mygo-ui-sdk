package tahoe

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/ui"
)

func Icon(c *ui.Context, name string, fallback *ui.SVG, size float32, color ui.Color) ui.Element {
	if fallback != nil && (!mygo.App.IsReady() || !sfsymbols.Available()) {
		return ui.Icon(c, fallback).Size(size, size).FontSize(size).TextColor(color).Role(ui.RoleImage).Label(name)
	}
	return sfsymbols.Symbol(c, name).Size(size).Color(color).Fallback(fallback).Element
}
