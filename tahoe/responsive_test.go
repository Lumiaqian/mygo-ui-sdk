package tahoe

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func saveEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	root := os.Getenv("TAHOE_SNAPSHOTS")
	if root == "" {
		return
	}
	dir := filepath.Join(root, "probes")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, tt.Image())
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}
}

func TestHeaderCenterLeadingAndPriority(t *testing.T) {
	const title = "Software update preferences"
	const badge = "New version"
	var cut ui.Reader[bool]
	closeCount := 0
	view := func(align HeaderAlign) func() {
		return func() {
			cut = PanelHeaderWith(HeaderOptions{Align: align, Title: title, Right: func() {
				Primary.Button(nil, badge, "").OnClick(func() { closeCount++ })
			}}).Truncated()
		}
	}
	prefs := ui.TesterOptions{Dark: true, Preferences: ui.Preferences{TextScale: 1.5, HighContrast: true}}
	bar := ui.TitleBar{Left: 75, Right: 10, Height: 42}
	tt := ui.NewTesterWith(view(HeaderCenter), 600, 110, prefs)
	tt.SetTitleBar(bar)
	tt.Advance(time.Second)
	centered, _ := tt.Find(title)
	if math.Abs(float64(center(centered).X-300)) > 1 || cut.Peek() {
		t.Fatalf("wide title not centered: %v truncated=%t", centered, cut.Peek())
	}
	t.Logf("Centered title midpoint %.2f in 600pt, native left inset %.0f", center(centered).X, bar.Left)
	saveEvidence(t, tt, "header-centered-en-dark-150")

	tt.Resize(315, 110)
	tt.Advance(time.Second)
	heading, _ := tt.Find(title)
	right, _ := tt.AccessByRole(ui.RoleButton, badge)
	if !cut.Peek() || heading.X < 87 || heading.X+heading.W > right.Bounds.X || right.Bounds.X+right.Bounds.W > 297 {
		t.Fatalf("narrow title/trailing control overlap: title=%v right=%v truncated=%t", heading, right, cut.Peek())
	}
	// Clamped accessibility bounds and Truncated alone do not detect ink
	// that a non-wrapping text run still paints outside its layout box.
	img := tt.Image()
	for y := int(heading.Y); y < int(heading.Y+heading.H); y++ {
		for x := int(right.Bounds.X+right.Bounds.W) + 2; x < img.Bounds().Dx(); x++ {
			pixel := img.RGBAAt(x, y)
			if pixel.R > 170 && pixel.G > 170 && pixel.B > 170 {
				t.Fatalf("title painted beyond the accessory at (%d,%d)", x, y)
			}
		}
	}
	target := uitest.ClipTarget{Role: ui.RoleText, Name: title}
	uitest.AssertNoClip(t, tt, nil, uitest.ClipOptions{
		Viewport: ui.Size{Width: 315, Height: 110}, AllowTruncation: []uitest.ClipTarget{target},
		Text: []uitest.ClipProbe{{Target: target, Truncated: cut}},
	})
	saveEvidence(t, tt, "header-ellipsized-en-dark-150")
	if err := tt.Click(badge); err != nil || closeCount != 1 {
		t.Fatalf("trailing action lost mouse access: count=%d err=%v", closeCount, err)
	}

	leading := ui.NewTesterWith(view(HeaderLeading), 600, 110, prefs)
	leading.SetTitleBar(bar)
	leading.Advance(time.Second)
	if b, _ := leading.Find(title); math.Abs(float64(b.X-87)) > 1 {
		t.Fatalf("leading title did not honor the traffic lights: %v", b)
	}
	saveEvidence(t, leading, "header-leading-en-dark-150")
}

func TestSegmentedNarrowCompressionAndLens(t *testing.T) {
	labels := []string{"Follow System", "Light", "Dark"}
	selected := ui.NewSignal(0)
	var cut ui.Reader[bool]
	tt := ui.NewTesterWith(func() {
		track := SegmentedControl(selected, SegmentedOptions{
			Key: "app-mode", Label: "Appearance mode", Labels: labels, FillWidth: true, MaxWidth: 500,
		})
		cut = track.Truncated()
	}, 560, 70, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{TextScale: 1.5, HighContrast: true}})
	tt.Advance(time.Second)
	if group, ok := tt.AccessByRole(ui.RoleRadioGroup, "Appearance mode"); !ok || group.Bounds.W != 500 {
		t.Fatalf("missing stable accessible group or width cap: %+v", group)
	}
	if _, ok := tt.AccessNamed("app-mode"); ok {
		t.Fatal("internal key exposed as an accessible name")
	}
	width := func(label string) float32 { b, _ := tt.Find(label); return b.W }
	checkEqual := func() {
		if math.Abs(float64(width(labels[0])-width(labels[1]))) > 1 || cut.Peek() {
			t.Fatalf("expected equal segments and no truncation: %v, %v; truncated=%t", width(labels[0]), width(labels[1]), cut.Peek())
		}
	}
	checkEqual()
	tt.Resize(465, 70)
	tt.Advance(time.Second)
	checkEqual()
	tt.Resize(230, 70)
	tt.Advance(time.Second)
	if width(labels[0]) <= 1.2*width(labels[1]) || cut.Peek() {
		t.Fatalf("expected proportional segments without ellipsis: %v, %v; truncated=%t", width(labels[0]), width(labels[1]), cut.Peek())
	}
	saveEvidence(t, tt, "segmented-proportional-en-dark-150")
	first, _ := tt.Find(labels[0])
	last, _ := tt.Find(labels[2])
	tt.Press(center(first), 0)
	tt.MoveTo(center(last))
	tt.Advance(100 * time.Millisecond)
	if selected.Peek() != 0 {
		t.Fatal("the lens committed while the pointer was still held")
	}
	saveEvidence(t, tt, "segmented-drag-en-dark-150")
	tt.Release(center(last))
	tt.Advance(time.Second)
	if selected.Peek() != 2 || !tt.Focused(labels[2]) {
		t.Fatalf("unequal-width drag selected %d focused=%v", selected.Peek(), tt.Focused(labels[2]))
	}
	saveEvidence(t, tt, "segmented-released-en-dark-150")
	tt.Resize(150, 70)
	tt.Advance(time.Second)
	if !cut.Peek() || !tt.Focused(labels[2]) {
		t.Fatalf("narrow ellipsis or focus lost: truncated=%t focused=%t", cut.Peek(), tt.Focused(labels[2]))
	}
	for _, label := range labels {
		item, ok := tt.AccessByRole(ui.RoleRadio, label)
		if !ok || item.Bounds.X+item.Bounds.W > 150 || item.Offscreen {
			t.Fatalf("clip or missing full option label %q: %v", label, item)
		}
	}
	target := uitest.ClipTarget{Role: ui.RoleRadioGroup, Name: "Appearance mode"}
	uitest.AssertNoClip(t, tt, nil, uitest.ClipOptions{Viewport: ui.Size{Width: 150, Height: 70},
		Text: []uitest.ClipProbe{{Target: target, Truncated: cut}}, AllowTruncation: []uitest.ClipTarget{target}})
	saveEvidence(t, tt, "segmented-ellipsis-en-dark-150")
}

func TestSelectPointerFocusCheckAndFlip(t *testing.T) {
	selected := ui.NewSignal(1)
	var changes int
	tt := ui.NewTesterWith(func() {
		Select(selected, SelectOptions{Key: "sort-order", Label: "Sort by", Options: []string{"Title", "Date added", "Last opened"}}).
			OnChange(func() { changes++ }).Style(s.Position(s.Absolute), s.Top(210), s.Left(20))
	}, 310, 270, ui.TesterOptions{Dark: true})
	trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Sort by")
	tt.ClickAt(center(trigger.Bounds))
	if err := tt.Hover("Date added"); err != nil {
		t.Fatal(err)
	}
	panel, ok := tt.AccessByRole(ui.RoleList, "Sort by")
	if !ok || math.Abs(float64(trigger.Bounds.Y-panel.Bounds.Y-panel.Bounds.H-6)) > .8 {
		t.Fatalf("expected popup 6pt above trigger: popup=%+v trigger=%+v", panel.Bounds, trigger.Bounds)
	}
	date, ok := tt.AccessByRole(ui.RoleListItem, "Date added")
	if !ok || !tt.Focused("Date added") || !tt.Checked("Date added") {
		t.Fatalf("selected hover lost focus or check state: %+v", date)
	}
	img := tt.Image()
	whiteCheckPixels := 0
	for y := int(center(date.Bounds).Y) - 6; y <= int(center(date.Bounds).Y)+6; y++ {
		for x := int(date.Bounds.X+date.Bounds.W) - 23; x < int(date.Bounds.X+date.Bounds.W)-6; x++ {
			c := img.RGBAAt(x, y)
			if c.R >= 235 && c.G >= 235 && c.B >= 235 {
				whiteCheckPixels++
			}
		}
	}
	if whiteCheckPixels < 4 {
		t.Fatalf("hovered selected row did not paint a white checkmark (%d pixels)", whiteCheckPixels)
	}
	saveEvidence(t, tt, "select-flipped-selected-hover")
	last, _ := tt.AccessByRole(ui.RoleListItem, "Last opened")
	tt.ClickAt(center(last.Bounds))
	if selected.Peek() != 2 || changes != 1 || !tt.Focused("Sort by") {
		t.Fatalf("mouse did not select exactly once and restore focus: value=%d changes=%d focus=%t", selected.Peek(), changes, tt.Focused("Sort by"))
	}
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != 0 || changes != 2 || !tt.Focused("Sort by") {
		t.Fatalf("keyboard did not select and restore focus: value=%d changes=%d", selected.Peek(), changes)
	}
}

func TestSelectChevronTracksTextScaleInMountedTrigger(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		WithTheme(Config{SVGOnly: true, Appearance: Dark}, func() {
			Select(ui.NewSignal(0), SelectOptions{Label: "Sort by", Options: []string{"Title", "Date added"}})
		})
	}, 280, 100, ui.TesterOptions{Dark: true})
	inkHeight := func() int {
		b, ok := tt.Find("Sort by")
		if !ok {
			t.Fatal("missing Select trigger")
		}
		frame := tt.Image()
		top, bottom := int(b.Y+b.H), int(b.Y)
		for y := int(b.Y) + 3; y < int(b.Y+b.H)-3; y++ {
			for x := int(b.X+b.W) - 34; x < int(b.X+b.W)-8; x++ {
				p := frame.RGBAAt(x, y)
				if p.R > 105 && p.G > 105 && p.B > 105 {
					top, bottom = min(top, y), max(bottom, y+1)
				}
			}
		}
		return bottom - top
	}
	small := inkHeight()
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Advance(time.Second)
	if large := inkHeight(); small < 5 || large < small+3 {
		t.Fatalf("chevron did not grow with the mounted trigger: 100%%=%dpx 150%%=%dpx", small, large)
	}
}

func TestFormRowKeepsFocusAndScrollBodyInsets(t *testing.T) {
	var edit ui.Element
	value := ui.NewSignal("Draft")
	tt := ui.NewTesterWith(func() {
		ContentPanel(nil).Children(func() {
			ScrollBody(func() {
				SettingsSection("Settings",
					func() {
						FormRow(FormRowOptions{Label: "Library name", Description: "Used across devices.", Control: func() {
							edit = TextInput(value).Label("Edit library name").Style(s.Width(150))
						}})
					},
					func() { ui.Box().Style(s.Height(170)) },
					func() { ui.Button("Last row").Style(s.Height(28)) })
			})
			ui.Button("Fixed footer").Style(s.Height(32), s.Shrink(0))
		})
	}, 560, 210, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 1.5, HighContrast: true}})
	tt.Advance(time.Second)
	label, _ := tt.Find("Library name")
	if edit.Bounds().X < label.X+label.W {
		t.Fatalf("wide row not aligned: label=%v editor=%v", label, edit.Bounds())
	}
	if err := tt.Focus("Edit library name"); err != nil {
		t.Fatal(err)
	}
	id := edit.ID()
	tt.Resize(350, 210)
	tt.Advance(time.Second)
	label, _ = tt.Find("Library name")
	if !tt.Focused("Edit library name") || edit.ID() != id || edit.Bounds().Y <= label.Y+label.H {
		t.Fatalf("stacked row lost editor or focus: label=%v editor=%v", label, edit.Bounds())
	}
	saveEvidence(t, tt, "form-scroll-top-en-light-150")
	tt.Scroll(ui.Point{X: 230, Y: 145}, 0, 1000)
	tt.Advance(time.Second)
	last, ok := tt.AccessByRole(ui.RoleButton, "Last row")
	footer, _ := tt.AccessByRole(ui.RoleButton, "Fixed footer")
	if !ok || last.Offscreen || last.Bounds.H != 28 || footer.Bounds.Y-last.Bounds.Y-last.Bounds.H < 16 ||
		last.Bounds.X < 18 || last.Bounds.X+last.Bounds.W > 332 {
		t.Fatalf("scroll bottom or gutter: last=%+v footer=%+v", last.Bounds, footer.Bounds)
	}
	t.Logf("Scroll bottom: last row %+v, footer starts %.2f", last.Bounds, footer.Bounds.Y)
	saveEvidence(t, tt, "form-scroll-end-en-light-150")
}

func TestGlassSeparationDarkInputAndControlScale(t *testing.T) {
	const backdrop = "#1a2539"
	var knob, badge, input ui.Element
	tt := ui.NewTesterWith(func() {
		WithTheme(Config{Appearance: Dark}, func() {
			ui.Column().Style(s.Background(s.Hex(backdrop)), s.Gap(12), s.Padding(10)).Children(func() {
				GlassGroup(14, 10, func(add func(ui.Element) ui.Element) {
					for _, name := range []string{"One", "Two"} {
						add(ui.Box().Label(name).Role(ui.RoleGroup).Style(s.Width(60), s.Height(30)))
					}
				})
				input = TextInput(ui.NewSignal("")).Label("Editor")
				knob = IconToolControl(defaultCheck, "Tool", "", false, false, s.Transparent)
				badge = StatusBadge("Ready", true)
			})
		})
	}, 260, 185, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{TextScale: 1.5}})
	tt.Advance(time.Second)
	one, _ := tt.Find("One")
	two, _ := tt.Find("Two")
	img := tt.Image()
	gap := img.RGBAAt(int((one.X+one.W+two.X)/2), int(center(one).Y))
	if gap.R != 26 || gap.G != 37 || gap.B != 57 || two.X-one.X-one.W != 10 {
		t.Fatalf("glass panes bridged a 10pt gap: %v at %v and %v", gap, one, two)
	}
	b := input.Bounds()
	edge := img.RGBAAt(int(center(b).X), int(b.Y))
	inside := img.RGBAAt(int(center(b).X), int(center(b).Y))
	if edge.R < 80 || inside.R > 35 || edge.R-inside.R < 48 {
		t.Fatalf("dark editor lost boundary: edge=%v interior=%v", edge, inside)
	}
	if knob.Bounds().W != 34 || knob.Bounds().H != 34 || badge.Bounds().H != 33 {
		t.Fatalf("150%% metrics: tool=%v badge=%v", knob.Bounds(), badge.Bounds())
	}
	saveEvidence(t, tt, "glass-separation-dark-editor-scale-150")
}
