package uitest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// MatrixSize supplies a named viewport in DIPs.
type MatrixSize struct {
	Name          string
	Width, Height float32
}

type MatrixAccessibility struct {
	Name        string
	Preferences ui.Preferences
}

type MatrixCase struct {
	Locale        string
	Dark          bool
	Size          MatrixSize
	Accessibility MatrixAccessibility // includes the matrix text scale
}

func (c MatrixCase) Name() string {
	theme := "light"
	if c.Dark {
		theme = "dark"
	}
	locale := c.Locale
	if locale == "" {
		locale = "default"
	}
	return fmt.Sprintf("%s-%s-%s-%g-%s", c.Size.Name, locale, theme,
		c.Accessibility.Preferences.TextScale*100, c.Accessibility.Name)
}

type MatrixOptions struct {
	Locales       []string
	Themes        []bool // false for light, true for dark
	TextScales    []float32
	Sizes         []MatrixSize
	Accessibility []MatrixAccessibility
	Audit         func(MatrixCase) AuditOptions
	Clip          func(MatrixCase) ClipOptions
	// Prepare can open the same kind of popup or navigate to a state in each case.
	Prepare func(*testing.T, *ui.Tester, MatrixCase)
	Verify  func(*testing.T, *ui.Tester, MatrixCase)
	// SnapshotDir is optional and defaults to SNAPSHOT_DIR, if set.
	SnapshotDir string
}

// AssertResponsiveMatrix mounts each case afresh. Snapshots show the viewport
// after preparation. The final geometry audit reads that same mounted case.
func AssertResponsiveMatrix(t *testing.T, buildView func(MatrixCase) func(), opts MatrixOptions) {
	t.Helper()
	locales := opts.Locales
	if len(locales) == 0 {
		locales = []string{""}
	}
	themes := opts.Themes
	if len(themes) == 0 {
		themes = []bool{false, true}
	}
	scales := opts.TextScales
	if len(scales) == 0 {
		scales = []float32{1, 1.5}
	}
	a11y := opts.Accessibility
	if len(a11y) == 0 {
		a11y = []MatrixAccessibility{{Name: "standard"}}
	}
	if len(opts.Sizes) == 0 {
		t.Fatal("responsive matrix needs at least one viewport size")
	}
	dir := opts.SnapshotDir
	if dir == "" {
		dir = os.Getenv("SNAPSHOT_DIR")
	}
	used := map[string]bool{}
	for _, locale := range locales {
		for _, dark := range themes {
			for _, scale := range scales {
				for _, size := range opts.Sizes {
					for _, access := range a11y {
						access.Preferences.TextScale = scale
						c := MatrixCase{Locale: locale, Dark: dark, Size: size, Accessibility: access}
						name := c.Name()
						if used[name] || filepath.Base(name) != name || size.Width <= 0 || size.Height <= 0 || scale <= 0 {
							t.Fatalf("invalid or duplicate responsive matrix case %q", name)
						}
						used[name] = true
						t.Run(name, func(t *testing.T) { runMatrixCase(t, buildView, opts, c, dir) })
					}
				}
			}
		}
	}
}

func runMatrixCase(t *testing.T, buildView func(MatrixCase) func(), opts MatrixOptions, c MatrixCase, dir string) {
	t.Helper()
	tt := ui.NewTesterWith(buildView(c), c.Size.Width, c.Size.Height,
		ui.TesterOptions{Dark: c.Dark, Preferences: c.Accessibility.Preferences,
			ReduceMotion: c.Accessibility.Preferences.ReduceMotion})
	if c.Locale != "" {
		tt.SetLocale(c.Locale)
	}
	settleLayout(tt)
	if opts.Prepare != nil {
		opts.Prepare(t, tt, c)
		settleLayout(tt)
	}
	var audit AuditOptions
	if opts.Audit != nil {
		audit = opts.Audit(c)
	}
	AssertAgentReady(t, tt, audit)
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := writeSnapshotPNG(tt, filepath.Join(dir, c.Name()+".png")); err != nil {
			t.Fatal(err)
		}
	}
	var clip ClipOptions
	if opts.Clip != nil {
		clip = opts.Clip(c)
	}
	clip.Viewport = ui.Size{Width: c.Size.Width, Height: c.Size.Height}
	AssertNoClip(t, tt, nil, clip)
	if opts.Verify != nil {
		opts.Verify(t, tt, c)
	}
}
