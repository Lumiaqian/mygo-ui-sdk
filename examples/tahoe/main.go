package main

import (
	"flag"
	"log"
	"strings"

	"github.com/Lumiaqian/mygo-ui-sdk/tahoe"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type library struct {
	name  *ui.Signal[string]
	sync  *ui.Signal[bool]
	mode  *ui.Signal[int]
	sort  *ui.Signal[int]
	saved *ui.Signal[bool]
}

type libraryText struct {
	title, ready, saved, general, name, initialName, sort, sync, appearance, layout, preview, save string
	modes, orders                                                                                  []string
}

func copyFor(locale string) libraryText {
	if strings.HasPrefix(locale, "zh") {
		return libraryText{
			title: "资料库偏好设置", ready: "就绪", saved: "已保存", general: "常规", name: "资料库名称",
			initialName: "个人资料库", sort: "排序方式", sync: "跨设备同步", appearance: "外观", layout: "内容布局", preview: "预览", save: "保存偏好设置",
			modes: []string{"跟随系统", "网格", "列表", "缩略图"}, orders: []string{"标题", "添加日期", "最近打开"},
		}
	}
	return libraryText{
		title: "Library preferences", ready: "Ready", saved: "Saved", general: "General", name: "Library name",
		initialName: "Personal library", sort: "Sort by", sync: "Sync across devices", appearance: "Appearance", layout: "Content layout", preview: "Preview", save: "Save preferences",
		modes: []string{"Follow System", "Grid", "List", "Filmstrip"}, orders: []string{"Title", "Date added", "Last opened"},
	}
}

func newLibrary(copy libraryText) *library {
	return &library{ui.NewSignal(copy.initialName), ui.NewSignal(true), ui.NewSignal(0), ui.NewSignal(1), ui.NewSignal(false)}
}

func (lib *library) view(w *mygo.Window, cfg tahoe.Config, copy libraryText, probe func(name string, element ui.Element)) {
	tahoe.WithTheme(cfg, func() {
		tahoe.ContentPanel(w).Children(func() {
			header := tahoe.PanelHeader(nil, copy.title, func() {
				ui.Show(lib.saved, func() {
					tahoe.StatusBadge(copy.saved, true)
				}, func() {
					tahoe.StatusBadge(copy.ready, true)
				})
			})
			if probe != nil {
				probe(copy.title, header)
			}
			tahoe.ScrollBody(func() {
				tahoe.SettingsSection(copy.general,
					func() {
						tahoe.FormRow(tahoe.FormRowOptions{Label: copy.name, Control: func() {
							tahoe.TextInput(lib.name).Label(copy.name).Style(s.Width(174), s.MaxWidth(s.Fill))
						}})
					},
					func() {
						tahoe.FormRow(tahoe.FormRowOptions{Label: copy.sort, Control: func() {
							selectTrigger := tahoe.Select(lib.sort, tahoe.SelectOptions{
								Key: "sort-order", Label: copy.sort, Options: copy.orders,
							})
							if probe != nil {
								probe(copy.sort, selectTrigger)
							}
						}})
					},
					func() {
						tahoe.Switch("sync", lib.sync, copy.sync).Style(s.Padding(8, 0))
					})
				tahoe.SettingsSection(copy.appearance, func() {
					const rowPadding, labelWeight = float32(9), 500
					c := ui.Current()
					labelSize := func() float32 {
						scale := c.Preferences().TextScale
						if scale <= 0 {
							scale = 1
						}
						return 12.5 * scale
					}
					insets := func() s.Edges {
						size := labelSize()
						line := c.ShapeText(copy.layout, s.Of(s.FontSize(size), s.FontWeight(labelWeight)), 0)
						// Share the line box's extra height between the insets.
						compensation := min(rowPadding, max(0, line.Height-size)/2)
						return s.Pad(rowPadding-compensation, 0, rowPadding+compensation)
					}
					ui.Column().Style(s.Padding(insets), s.Gap(8)).Children(func() {
						ui.Text(copy.layout).Style(s.FontSize(labelSize), s.FontWeight(labelWeight))
						group := tahoe.SegmentedControl(lib.mode, tahoe.SegmentedOptions{
							Key: "content-layout", Label: copy.layout, Labels: copy.modes, FillWidth: true,
						})
						if probe != nil {
							probe(copy.layout, group)
						}
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Height(62), s.Radius(12), s.Background(s.RGB(26, 37, 57)),
					s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					tahoe.MediaPill(copy.preview).Style(s.AlignSelf(s.Center))
				})
			})
			ui.Row().Style(s.Padding(12, 18), s.Justify(s.End), s.Shrink(0)).Children(func() {
				tahoe.Primary.Button(nil, copy.save, "").OnClick(func() { lib.saved.Set(true) })
			})
			if w != nil {
				tahoe.HandleWindowShortcuts(func() { w.Close() })
			}
		})
	})
}

func main() {
	locale := flag.String("locale", "en", "language tag for the example")
	appearance := flag.String("appearance", "", "light, dark, or empty to follow the system")
	flag.Parse()
	cfg := tahoe.Config{Appearance: tahoe.Appearance(*appearance), GlassLevel: tahoe.Clear}
	copy := copyFor(*locale)
	mygo.App.SetLanguages(*locale)
	mygo.App.WhenReady(func() {
		state := newLibrary(copy)
		var w *mygo.Window
		w = mygo.NewWindow(mygo.WindowOptions{
			Title: copy.title, Width: 560, Height: 620, MinWidth: 390, MinHeight: 620,
			TitleBarStyle: mygo.TitleBarHiddenInset,
			Content:       ui.View(func() { state.view(w, cfg, copy, nil) }),
		})
		tahoe.ApplyContentWindow(w, cfg)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
