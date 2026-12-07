package tahoe

import (
	"sync"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	Accent     s.Color    // transparent selects the context accent
}
type themeScope struct {
	config func() Config
	theme  *ui.Signal[*ui.Theme]
}

// MyGo retains the scope of Themed through branches and attached popups.
// Associate the config with that scope, for its mounted lifetime.
var themeScopes sync.Map // *ui.Theme to *themeScope

func currentScope() *themeScope {
	c := ui.Current()
	scope, _ := themeScopes.Load(ui.Untrack(c.Theme))
	result, _ := scope.(*themeScope)
	return result
}

func configReader() func() Config {
	if scope := currentScope(); scope != nil {
		return scope.config
	}
	return func() Config { return Config{} }
}

// CurrentConfig returns the configuration of the enclosing Tahoe theme scope.
func CurrentConfig() Config { return configReader()() }

// WithTheme scopes a configuration to a subtree, including its popups.
func WithTheme(cfg Config, fn func()) {
	WithThemeFunc(func() Config { return cfg }, fn)
}

// WithThemeFunc scopes a signal-backed configuration to a subtree and
// its popups. Appearance, accent and glass changes update mounted elements.
func WithThemeFunc(config func() Config, fn func()) {
	c := ui.Current()
	parent := c.Theme
	if surrounding := currentScope(); surrounding != nil {
		parent = surrounding.theme.Get
	}
	scope := &themeScope{config: config, theme: ui.NewSignal[*ui.Theme](nil)}
	type themeInputs struct {
		parent *ui.Theme
		prefs  ui.Preferences
		mode   Appearance
		accent s.Color
	}
	ui.Watch(func() themeInputs {
		cfg := config()
		return themeInputs{parent(), c.Preferences(), cfg.Appearance, cfg.Accent}
	}, func(value themeInputs, _ themeInputs) {
		base := value.parent
		switch value.mode {
		case Light:
			base = ui.LightTheme().WithPreferences(value.prefs)
		case Dark:
			base = ui.DarkTheme().WithPreferences(value.prefs)
		}
		theme := *base
		theme.Accent = value.parent.Resolve(value.parent.Accent)
		if value.accent.A != 0 {
			theme = *base.WithAccent(value.accent)
		}
		theme.Focus = theme.Accent
		themeScopes.Store(&theme, scope)
		scope.theme.Set(&theme)
		ui.OnCleanup(func() { themeScopes.Delete(&theme) })
	})
	ui.Themed(scope.theme).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent)).Children(fn)
}

type AccentOption struct {
	ID    string
	Name  string
	Light s.Color
	Dark  s.Color
}

func AccentOptions() []AccentOption {
	return []AccentOption{
		{ID: "system", Name: "自动", Light: s.RGB(0, 122, 255), Dark: s.RGB(10, 132, 255)},
		{ID: "blue", Name: "海湾蓝", Light: s.RGB(0, 122, 255), Dark: s.RGB(10, 132, 255)},
		{ID: "purple", Name: "极光紫", Light: s.RGB(142, 68, 224), Dark: s.RGB(175, 108, 255)},
		{ID: "pink", Name: "珊瑚粉", Light: s.RGB(232, 62, 126), Dark: s.RGB(255, 92, 148)},
		{ID: "orange", Name: "暖日橙", Light: s.RGB(235, 108, 12), Dark: s.RGB(255, 149, 42)},
		{ID: "green", Name: "翡翠绿", Light: s.RGB(24, 162, 76), Dark: s.RGB(48, 209, 88)},
		{ID: "teal", Name: "松石青", Light: s.RGB(0, 148, 168), Dark: s.RGB(48, 198, 214)},
		{ID: "graphite", Name: "石墨灰", Light: s.RGB(94, 102, 114), Dark: s.RGB(142, 150, 164)},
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
