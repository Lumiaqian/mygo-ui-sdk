# Testing and Accessibility (`ui.Tester` + `uitest`)

Run tests windowlessly with `ui.NewTester` inside standard `go test`.

## 1. Minimum test for every new or refactored view

```go
tester := ui.NewTester(viewFn, 800, 600)

opts := uitest.AuditOptions{
	RequiredLabels:   []string{"Save", "Cancel"},
	RequireFocusable: true,
}
uitest.AssertAgentReady(t, tester, opts)
uitest.AssertThemeParity(t, tester, opts)
uitest.AssertDirectionParity(t, tester, opts)
```

## 2. What `uitest.Audit` catches

- `FindingUnnamedControl`: any interactive or focusable node with empty `Name`.
- `FindingDuplicateName`: multiple visible interactive controls sharing the same `Name` (breaks unambiguous agent targeting).
- `FindingMissingRequired`: a label listed in `RequiredLabels` or `RequiredInteractive` is absent from the visible accessibility tree.
- `FindingNonInteractiveRole`: a label listed in `RequiredInteractive` exists only as a passive container (e.g., raw `ui.Row`/`ui.Box` with `.Clicked()` instead of `ui.ButtonBase` or `behaviors`).
- `FindingNotFocusable`: an enabled interactive control is missing `Focusable` (when `RequireFocusable: true`).

## 3. Keyboard navigation verification

- `uitest.AssertKeyboardTabOrder(t, tester, []string{"First", "Second"})` checks sequential `Tab` order.
- `uitest.AssertRovingFocus(t, tester, ui.Horizontal, []string{"A", "B", "C"})` checks arrow keys, wrap-around, `Home`, and `End` inside a `FocusGroup`.
- Use `uitest.Snapshot(tester)` in failure logs to inspect every visible accessible node's `Role`, `Name`, `Value`, `Checked`, `Focusable`, and `Bounds`.

## 4. Editable fields, shortcuts and clipboard side effects

Give the editable element its own accessible name, for example
`ui.TextInput(c, &draft).Label("Annotation")`. A populated value can still
belong to an unnamed field. Audit the frame with the editor open.

Guard window shortcuts with `!c.FocusTakesText()` before calling
`c.Shortcut(...)`. Exercise the same key with the field unfocused and
focused. Use `tester.TypeKey(0, ui.Key1, "1")` to check both the resulting
text and the absence of a tool change.

For view-local text copies, use `c.Services().WriteClipboard(text)` and
assert `tester.Clipboard()`. For application code using native clipboard
APIs, inject a copy callback and capture its argument in the test.
`ui.NewTester` supplies a headless host. An off-main-thread
`mygo.RunOnMain` waits for the native event loop, so exercise that path in
a native integration test with a running loop.

## First-screen controls

Render independent testers at the default window size and at the same width
with enough height for the full controls. Navigate both to the same state
and settle animations. For controls whose positions should stay fixed, check
their visible bounds and the viewport rectangle in logical units:

```go
if err := uitest.CheckFirstScreen(viewport, full, ui.Rect{W: 500, H: 488}, ui.RoleRadio, "HEX", "RGB"); err != nil {
    t.Fatal(err)
}
```

## Optional visual review

Call `uitest.SaveThemeSnapshots(tester, os.Getenv("PREVIEW_DIR"), "toolbar", initialDark)`
and check the returned error. An empty directory skips capture. Inspect the
light and dark PNGs for contrast and layout. Pass the current tester theme
for restoration. Each capture advances simulated time by one second, so use
a stable fixture for countdowns or other time-sensitive states. For golden
comparisons, advance finite animations to their endpoint before capture.
Light and dark are captured one simulated second apart. For a looping
indicator or a specific transition frame, render a fixed progress value in
the fixture so both themes show the same phase.

## Headless validation

Run `CGO_ENABLED=0 go test -count=1 ./...`, then
`go test -race -count=1 ./...` and `go vet ./...`.
In application modules declaring the MyGo tool, also run `go tool mygo vet .`.
