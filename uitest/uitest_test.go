package uitest_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Lumiaqian/mygo-ui-sdk/uitest"
)

func TestAuditDetectsUnnamedDuplicateAndMissing(t *testing.T) {
	tester := ui.NewTester(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			// Unnamed focusable button.
			ui.ButtonBase().Key("unnamed").Style(s.Width(32), s.Height(32))
			// Duplicate interactive label.
			ui.Button("Save").Key("dup-1")
			ui.Button("Save").Key("dup-2")
		})
	}, 400, 300)

	findings := uitest.Audit(tester, uitest.AuditOptions{
		RequiredLabels:   []string{"Save", "Cancel"},
		RequireFocusable: true,
	})

	wantKinds := map[uitest.FindingKind]bool{
		uitest.FindingUnnamedControl:  false,
		uitest.FindingDuplicateName:   false,
		uitest.FindingMissingRequired: false,
	}
	for _, f := range findings {
		if _, ok := wantKinds[f.Kind]; ok {
			wantKinds[f.Kind] = true
		}
	}
	for kind, found := range wantKinds {
		if !found {
			t.Errorf("expected finding kind %s, got findings=%v", kind, findings)
		}
	}
}

func TestAssertAgentReadyAndParityPass(t *testing.T) {
	synced := ui.NewSignal(false)
	tester := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			ui.Checkbox(synced, "Auto Sync").Key("sync")
			ui.Button("Apply").Key("apply")
		})
	}, 400, 300)

	opts := uitest.AuditOptions{
		RequiredLabels:   []string{"Auto Sync", "Apply"},
		RequireFocusable: true,
	}
	uitest.AssertAgentReady(t, tester, opts)
	uitest.AssertThemeParity(t, tester, opts)
	uitest.AssertDirectionParity(t, tester, opts)
	uitest.AssertKeyboardTabOrder(t, tester, []string{"Auto Sync", "Apply"})
}

func TestAuditDetectsNonInteractiveBoxClick(t *testing.T) {
	tester := ui.NewTester(func() {
		ui.Row().Key("fake-btn").Label("Fake Button").Style(s.Width(80), s.Height(28)).OnClick(func() {})
	}, 200, 100)

	findings := uitest.Audit(tester, uitest.AuditOptions{
		RequiredInteractive: []string{"Fake Button"},
		RequireFocusable:    true,
	})
	if len(findings) != 1 || findings[0].Kind != uitest.FindingNonInteractiveRole {
		t.Fatalf("expected FindingNonInteractiveRole, got %v", findings)
	}
}

func TestAssertRovingFocus(t *testing.T) {
	tester := ui.NewTester(func() {
		ui.Row().Key("tb").Role(ui.RoleToolbar).Label("Actions").FocusGroup(ui.Horizontal).Style(s.Gap(4)).Children(func() {
			ui.Button("Cut").Key("a")
			ui.Button("Copy").Key("b")
			ui.Button("Paste").Key("c")
		})
	}, 400, 100)

	tester.Key(0, ui.KeyTab)
	uitest.AssertRovingFocus(t, tester, ui.Horizontal, []string{"Cut", "Copy", "Paste"})
}

func TestUnnamedTextField(t *testing.T) {
	value := ui.NewSignal("draft")
	label := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.TextInput(value).Label(label)
	}, 300, 100)
	findings := uitest.Audit(tt, uitest.AuditOptions{})
	if len(findings) != 1 || findings[0].Kind != uitest.FindingUnnamedControl ||
		findings[0].Role != ui.RoleTextField || !strings.Contains(findings[0].Detail, "Label(...) on the text field") {
		t.Fatalf("unexpected text field diagnostics: %v", findings)
	}
	label.Set("Annotation")
	tt.Frame()
	uitest.AssertAgentReady(t, tt, uitest.AuditOptions{RequiredInteractive: []string{label.Peek()}, RequireFocusable: true})
}

func TestClipboardShortcutWhileEditing(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.TextInput(value).Label("Annotation")
		ui.Shortcut(0, ui.Key1, func() {
			if !c.FocusTakesText() {
				c.WriteClipboard("tool 1")
			}
		})
	}, 300, 100)
	tt.Key(0, ui.Key1)
	if got := tt.Clipboard(); got != "tool 1" {
		t.Fatalf("shortcut clipboard = %q", got)
	}
	tt.SetClipboard("original")
	if err := tt.Click("Annotation"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.Key1)
	tt.Type("1")
	if got := tt.Clipboard(); got != "original" || value.Peek() != "1" {
		t.Fatalf("while editing: clipboard=%q input=%q", got, value.Peek())
	}
}
