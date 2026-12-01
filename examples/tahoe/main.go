package main

import (
	"github.com/Lumiaqian/mygo-ui-sdk/tahoe"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"log"
)

type library struct {
	name  string
	sync  bool
	mode  int
	saved bool
}

func (s *library) view(c *ui.Context) {
	tahoe.WithTheme(c, tahoe.Config{}, func() {
		p := tahoe.CurrentPalette(c)
		tahoe.ContentPanel(c, nil).Children(func() {
			tahoe.PanelHeader(c, nil, "Library preferences", nil)
			tahoe.Hairline(c)
			ui.Column(c).Padding(20).Gap(16).Children(func() {
				tahoe.Card(c, ui.Column(c)).Padding(16).Gap(12).Children(func() {
					ui.Text(c, "Library name").TextColor(p.Text)
					tahoe.TextInput(c, &s.name).Label("Library name")
					tahoe.Switch(c, "sync", &s.sync, "Sync across devices")
					if n := tahoe.Segmented(c, "Layout", s.mode, []string{"Grid", "List"}); n >= 0 {
						s.mode = n
					}
				})
				tahoe.FloatingCapsule(c, ui.Row(c).AlignSelf(ui.Center).AlignItems(ui.Center).Padding(5).Gap(8), 20, p.PanelRim).Children(func() {
					if s.saved {
						tahoe.StatusBadge(c, "Saved", true)
					}
					if tahoe.Primary.Button(c, nil, "Save preferences", "Save changes") {
						s.saved = true
					}
				})
			})
		})
	})
}
func main() {
	state := library{name: "Personal library", sync: true}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Library preferences", Width: 420, Height: 320, Content: ui.View(state.view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
