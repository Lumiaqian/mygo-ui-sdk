package tahoe

import (
	"github.com/egoist/mygo/ui"
)

func PanelHeader(c *ui.Context, ic *ui.SVG, title string, rightContent func()) {
	p := CurrentPalette(c)
	bar := c.TitleBar()
	header := ui.Row(c).Height(max(TextSize(c, 48), bar.Height)).Padding(0, max(18, bar.Right), 0, max(18, bar.Left+12)).Gap(8).AlignItems(ui.Center).ZIndex(2).DragWindow()
	header.Children(func() {
		if ic != nil {
			ui.Icon(c, ic).FontSize(15).TextColor(p.Accent)
		}
		ui.Text(c, title).FontSize(TextSize(c, 13.5)).FontWeight(600).NoWrap().TextColor(p.Text)
		ui.Spacer(c)
		if rightContent != nil {
			rightContent()
		}
	})
}
func HandleWindowShortcuts(c *ui.Context, closeWindow func()) bool {
	if closeWindow != nil && (c.Shortcut(0, ui.KeyEscape) || c.Shortcut(ui.Cmd, ui.KeyW)) {
		closeWindow()
		return true
	}
	return false
}
