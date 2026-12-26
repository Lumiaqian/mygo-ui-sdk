# Accessibility, clipping and snapshots

Mount the same retained view with `ui.NewTester(view, width, height)`. Use `ui.NewTesterWith` when initial appearance or preferences matter. Tests using `t.Parallel()` call `ui.TakeTurn(t)` before creating a tester or reading and writing its signals.

## Interaction and names

- `AssertAgentReady` checks roles, visible required names and focusability. Use `RequiredInteractive` to verify that a named element can be operated. Enable `DisallowRawKeyNames` to catch development keys used as radio-group or tab-list labels.
- `AssertThemeParity` and `AssertDirectionParity` check accessibility across appearance and direction. `AssertKeyboardTabOrder` and `AssertRovingFocus` check tab order, arrows, wrap and Home/End.
- Give the editor its own `Label` even when a separate visible row text names the setting. Exercise editing and the relevant shortcuts while it holds focus.
- Use `tt.AccessNamed`, `tt.AccessByRole` and `uitest.Snapshot` to inspect semantics. Pointer regressions should use actual hit tests such as `tt.ClickAt(ui.Point{X: x, Y: y})` and `tt.Press`/`MoveTo`/`Release`. Verify the resulting state and focus.

## Screenshot comparison

Use `uitest.Compare(reference, tt.Image(), 16)` on equal-size viewports with the same fixture, scale and appearance. Check its error first. Changed counts pixels where any channel exceeds the tolerance. Mean uses all RGB channels on a 0–255 scale after compositing over white. Inspect differences visually and verify behavior with real clicks and keys.

## Detect clipping

`AccessInfo.Bounds` is a clipped intersection. Compare it with the same node's `UnclippedBounds` from `tt.AccessAll()`. Follow `ParentID` to the ancestor's `ID` to identify intentional scrolling. A partially visible node can retain `Offscreen=false`, so an assertion that `X+W <= windowWidth` can pass on a clipped button.

```go
var cut ui.Reader[bool]
view := func() {
    name := ui.Text("Library preferences")
    cut = name.Truncated()
}
tt := ui.NewTester(view, 390, 620)
uitest.AssertNoClip(t, tt, nil, uitest.ClipOptions{
    Viewport: ui.Size{Width: 390, Height: 620},
    Text: []uitest.ClipProbe{{
        Target: uitest.ClipTarget{Role: ui.RoleText, Name: "Library preferences"},
        Truncated: cut,
    }},
})
```

Use a separately settled reference tester or let the checker expand the existing viewport in both dimensions. The checker compares visible bounds with the laid-out bounds and the expanded reference. Register a `Truncated()` reader in the view for text that must fit, including text inside accessibility leaf controls. As dimensions change, `Element.Size()` and text observations are updated after layout.

Use `IgnoreClip` for specific expected scroll or crop targets. Use `AllowTruncation` for an intentional ellipsis while retaining geometry checks on the same node. Match repeated role and name pairs with zero-based `Occurrence`. Use `CheckFirstScreen` for named, focusable controls in a fixed first-screen area at the same width. Use the two-axis check to test horizontal clipping.

## Release review

- Run `AssertResponsiveMatrix` for supported locales, light/dark appearance, 100%/150% text scale, minimum/default viewport and preferences including `ReduceTransparency` and `HighContrast`. Check English at 150% in the minimum window on every release. Use named cases and `Prepare` to exercise open overlays.
- Set `SNAPSHOT_DIR` or `MatrixOptions.SnapshotDir` to keep PNGs for inspection. Keep offscreen evidence distinct from real macOS window captures.
- Verify heading geometry against native controls, long segmented labels and focus, selected/hovered menu options and their checkmark, and scroll start/end. Check clipping separately in the footer and inside the scroll area.
- Run `go test -race ./...`, `CGO_ENABLED=0 go test ./...`, and the pinned `mygo vet .`. Investigate unexpected `Tester.Untracked()`, `StaticEffects()` or `OwnedWrites()` entries in new retained views.
