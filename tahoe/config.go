package tahoe

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type Appearance string

const (
	System Appearance = ""
	Light  Appearance = "light"
	Dark   Appearance = "dark"
)

type GlassLevel string

const (
	Regular GlassLevel = ""
	Clear   GlassLevel = "clear"
	Frosted GlassLevel = "frosted"
)

type Config struct {
	SVGOnly    bool       // Icon always draws the supplied SVG, including on macOS.
	Appearance Appearance // "light", "dark", or system (default)
	GlassLevel GlassLevel // "clear", "frosted", or regular (default)
	Accent     ui.Color   // transparent selects the context accent
}
type scopeKey struct{}

func configSlot(c *ui.Context) *Config {
	return ui.Local(c.Root(), scopeKey{}, func() Config { return Config{} })
}
func CurrentConfig(c *ui.Context) Config { return *configSlot(c) }
func WithTheme(c *ui.Context, cfg Config, fn func()) {
	slot := configSlot(c)
	previous := *slot
	*slot = cfg
	defer func() { *slot = previous }()
	theme := *c.Theme()
	switch cfg.Appearance {
	case "light":
		theme = *ui.LightTheme()
	case "dark":
		theme = *ui.DarkTheme()
	}
	theme.Accent = c.Theme().Accent
	if cfg.Accent.A != 0 {
		theme.Accent = cfg.Accent
	}
	theme.Focus = theme.Accent
	ui.Themed(c, &theme).Fill().Background(ui.Transparent).Children(fn)
}

type AccentOption struct {
	ID    string
	Name  string
	Light ui.Color
	Dark  ui.Color
}

func AccentOptions() []AccentOption {
	return []AccentOption{
		{ID: "system", Name: "自动", Light: ui.RGB(0, 122, 255), Dark: ui.RGB(10, 132, 255)},
		{ID: "blue", Name: "海湾蓝", Light: ui.RGB(0, 122, 255), Dark: ui.RGB(10, 132, 255)},
		{ID: "purple", Name: "极光紫", Light: ui.RGB(142, 68, 224), Dark: ui.RGB(175, 108, 255)},
		{ID: "pink", Name: "珊瑚粉", Light: ui.RGB(232, 62, 126), Dark: ui.RGB(255, 92, 148)},
		{ID: "orange", Name: "暖日橙", Light: ui.RGB(235, 108, 12), Dark: ui.RGB(255, 149, 42)},
		{ID: "green", Name: "翡翠绿", Light: ui.RGB(24, 162, 76), Dark: ui.RGB(48, 209, 88)},
		{ID: "teal", Name: "松石青", Light: ui.RGB(0, 148, 168), Dark: ui.RGB(48, 198, 214)},
		{ID: "graphite", Name: "石墨灰", Light: ui.RGB(94, 102, 114), Dark: ui.RGB(142, 150, 164)},
	}
}

// ApplyWindow configures a floating window's backing material and native buttons.
func ApplyWindow(w *mygo.Window, cfg Config) {
	if w == nil || w.IsDestroyed() {
		return
	}
	material := mygo.VibrancyGlass
	if cfg.GlassLevel == Clear {
		material = mygo.VibrancyGlassClear
	}
	if mygo.Theme.Preferences().ReduceTransparency {
		material = mygo.VibrancyNone
	}
	w.SetVibrancy(material)
	dark := cfg.Appearance == Dark || (cfg.Appearance != Light && mygo.Theme.IsDark())
	_, tint := glassTintSpecForMode(cfg.GlassLevel, dark)
	_ = w.SetVibrancyTint(tint)
	applyButtons(w, cfg)
}

// ApplyContentWindow configures an opaque content window.
func ApplyContentWindow(w *mygo.Window, cfg Config) {
	if w == nil || w.IsDestroyed() {
		return
	}
	w.SetVibrancy(mygo.VibrancyNone)
	applyButtons(w, cfg)
}
func applyButtons(w *mygo.Window, cfg Config) {
	source := mygo.ThemeSystem
	switch cfg.Appearance {
	case Light:
		source = mygo.ThemeLight
	case Dark:
		source = mygo.ThemeDark
	}
	w.SetWindowButtonsTheme(source)
	w.Invalidate()
}
