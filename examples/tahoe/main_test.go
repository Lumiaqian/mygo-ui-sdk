package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Lumiaqian/mygo-ui-sdk/tahoe"
	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
	"github.com/egoist/mygo/ui"
)

var snapshotConfig = tahoe.Config{GlassLevel: tahoe.Clear, SVGOnly: true}

func TestLibraryContentLayoutWidths(t *testing.T) {
	copy := copyFor("en")
	for _, tc := range []struct {
		name         string
		width, scale float32
		equal        bool
	}{
		{"default", 560, 1, true},
		{"reduced-padding", 480, 1, true},
		{"narrow", 390, 1, false},
		{"narrow-large-text", 390, 1.5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lib := newLibrary(copy)
			var truncated ui.Reader[bool]
			tt := ui.NewTesterWith(func() {
				lib.view(nil, snapshotConfig, copy, func(name string, el ui.Element) {
					if name == copy.layout {
						truncated = el.Truncated()
					}
				})
			}, tc.width, 620, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{TextScale: tc.scale}})
			tt.Advance(time.Second)

			group, ok := tt.AccessByRole(ui.RoleRadioGroup, copy.layout)
			if !ok {
				t.Fatal("missing content layout group")
			}
			var widths []float32
			var centers []ui.Point
			for _, name := range copy.modes {
				item, ok := tt.AccessByRole(ui.RoleRadio, name)
				if !ok || item.Offscreen {
					t.Fatalf("missing visible layout option %q", name)
				}
				bounds := item.Bounds
				widths = append(widths, bounds.W)
				centers = append(centers, ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
			}
			t.Logf("%gpt at %.0f%%: track=%gpt, segments=%vpt", tc.width, 100*tc.scale, group.Bounds.W, widths)
			if math.Abs(float64(group.Bounds.W+2*group.Bounds.X-tc.width)) > 1 {
				t.Fatalf("expected equal insets around the full row, got group bounds %+v", group.Bounds)
			}
			if equal := slices.Max(widths)-slices.Min(widths) <= 1; equal != tc.equal || truncated.Peek() {
				t.Fatalf("want equal segments=%t with full labels, got equal=%t and truncated=%t", tc.equal, equal, truncated.Peek())
			}
			tt.Press(centers[0], 0)
			tt.MoveTo(centers[1])
			if lib.mode.Peek() != 0 {
				t.Fatal("layout changed before release")
			}
			tt.Release(centers[2])
			if lib.mode.Peek() != 2 || !tt.Focused(copy.modes[2]) {
				t.Fatalf("drag should select and focus List, got selection %d", lib.mode.Peek())
			}
			tt.Key(0, ui.KeyLeft)
			if lib.mode.Peek() != 1 || !tt.Focused(copy.modes[1]) {
				t.Fatalf("left arrow should select and focus Grid, got selection %d", lib.mode.Peek())
			}
			tt.Advance(2 * time.Second)
			tt.Press(centers[1], 0)
			tt.Release(centers[2])
			if lib.mode.Peek() != 2 || !tt.Focused(copy.modes[2]) {
				t.Fatalf("release without a preceding move should select and focus List, got selection %d", lib.mode.Peek())
			}
		})
	}
}

func TestLibraryContentLayoutTitleFollowsTextScale(t *testing.T) {
	copy := copyFor("en")
	lib := newLibrary(copy)
	tt := ui.NewTester(func() { lib.view(nil, snapshotConfig, copy, nil) }, 560, 620)
	before, ok := tt.AccessByRole(ui.RoleText, copy.layout)
	if !ok {
		t.Fatal("missing Content layout title")
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Advance(time.Second)
	after, ok := tt.AccessByRole(ui.RoleText, copy.layout)
	track, found := tt.AccessByRole(ui.RoleRadioGroup, copy.layout)
	if !ok || !found || after.Bounds.H < before.Bounds.H*1.4 ||
		math.Abs(float64(track.Bounds.Y-after.Bounds.Y-after.Bounds.H-8)) > 1 {
		t.Fatalf("title and track did not reflow on the mounted view: before=%+v after=%+v track=%+v", before.Bounds, after.Bounds, track.Bounds)
	}
}

func TestLibraryResponsiveMatrix(t *testing.T) {
	for _, opened := range []bool{false, true} {
		state := "closed"
		if opened {
			state = "selected-hover"
		}
		t.Run(state, func(t *testing.T) {
			var probes []uitest.ClipProbe
			opts := uitest.MatrixOptions{
				Locales: []string{"en", "zh-Hans"},
				Sizes:   []uitest.MatrixSize{{Name: "default", Width: 560, Height: 620}, {Name: "narrow", Width: 390, Height: 620}},
				Accessibility: []uitest.MatrixAccessibility{
					{Name: "standard"},
					{Name: "reduce-transparency", Preferences: ui.Preferences{ReduceTransparency: true}},
					{Name: "high-contrast", Preferences: ui.Preferences{HighContrast: true}},
					{Name: "combined", Preferences: ui.Preferences{ReduceTransparency: true, HighContrast: true}},
				},
				Audit: func(c uitest.MatrixCase) uitest.AuditOptions {
					copy := copyFor(c.Locale)
					if opened {
						return uitest.AuditOptions{RequiredLabels: copy.orders}
					}
					return uitest.AuditOptions{
						RequiredInteractive: []string{copy.name, copy.sort, copy.sync, copy.save},
						RequiredLabels:      []string{copy.title, copy.layout},
						RequireFocusable:    true, DisallowRawKeyNames: true,
					}
				},
				Clip: func(c uitest.MatrixCase) uitest.ClipOptions {
					clip := uitest.ClipOptions{Text: probes}
					if c.Size.Name == "narrow" && c.Accessibility.Preferences.TextScale > 1 {
						// The last item can cross the scroll edge with stacked rows.
						// Verify checks its full bounds after scrolling.
						clip.IgnoreClip = []uitest.ClipTarget{{Role: ui.RoleText, Name: copyFor(c.Locale).preview}}
					}
					return clip
				},
				Prepare: func(t *testing.T, tt *ui.Tester, c uitest.MatrixCase) {
					tt.SetTitleBar(ui.TitleBar{Height: 32, Left: 74, Bottom: 25})
					if !opened {
						return
					}
					copy := copyFor(c.Locale)
					if err := tt.Click(copy.sort); err != nil {
						t.Fatal(err)
					}
					if err := tt.Hover(copy.orders[1]); err != nil {
						t.Fatal(err)
					}
					if !tt.Focused(copy.orders[1]) || !tt.Checked(copy.orders[1]) {
						t.Fatalf("selected and hovered option %q should keep focus and checked state", copy.orders[1])
					}
				},
				Verify: func(t *testing.T, tt *ui.Tester, c uitest.MatrixCase) {
					copy := copyFor(c.Locale)
					if opened {
						tt.Key(0, ui.KeyEscape)
					} else if err := tt.Click(copy.save); err != nil || !tt.HasExactText(copy.saved) {
						t.Fatalf("Save action: saved=%v error=%v", tt.HasExactText(copy.saved), err)
					}
					tt.Scroll(ui.Point{X: c.Size.Width / 2, Y: c.Size.Height / 2}, 0, c.Size.Height)
					tt.Advance(time.Second)
					preview := uitest.ClipTarget{Role: ui.RoleText, Name: copy.preview}
					if node, ok := tt.AccessByRole(preview.Role, preview.Name); !ok || node.Offscreen || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
						t.Fatalf("preview %q is not visible after scrolling: %+v", preview.Name, node)
					}
					for _, finding := range uitest.CheckNoClip(tt, nil, uitest.ClipOptions{}) {
						if finding.Target == preview {
							t.Error(finding)
						}
					}
				},
			}
			if root := os.Getenv("TAHOE_SNAPSHOTS"); root != "" {
				opts.SnapshotDir = filepath.Join(root, state)
			}
			uitest.AssertResponsiveMatrix(t, func(c uitest.MatrixCase) func() {
				copy := copyFor(c.Locale)
				lib := newLibrary(copy)
				return func() {
					probes = probes[:0]
					lib.view(nil, snapshotConfig, copy, func(name string, el ui.Element) {
						probes = append(probes, uitest.ClipProbe{Target: uitest.ClipTarget{Name: name}, Truncated: el.Truncated()})
					})
				}
			}, opts)
		})
	}
}
