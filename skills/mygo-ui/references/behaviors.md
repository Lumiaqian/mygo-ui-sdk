# Composable behaviors

The SDK uses the public retained MyGo UI API. Apply styling with `github.com/egoist/mygo/style`.

## Tab navigation

`NavList` moves focus and selection together on arrows and Home/End. It respects horizontal RTL direction and leaves editing keys to text inputs inside tabs.

## Reordering

Call `order := behaviors.Reorder(items, save)` once per rendered list. Bind each row with `order.Bind(index, row, handle)`. Use a dedicated handle for rows with switches. Offer keyboard-accessible buttons that call `order.Move(from, to)`. The destination is the final index, and the callback gets a new slice. Render a new list after saving.

## Pointer and selection

`TrackDrag(el, rest, opts, onEnd)` follows a primary pointer press and reports drag state as a reader. It uses window coordinates and clamps to the fixed or reactive bounds. `onEnd` receives the completed release and `WasDrag`, while cancellation just clears the gesture.

```go
res := behaviors.SwitchTrack(sync, behaviors.SwitchTrackOptions{
    Label: "Auto Sync", Min: 0, Max: 22,
})
res.Switch.Key("auto-sync").Style(s.Width(120), s.Height(32))
```

Bind the knob to `res.Target` and use `res.Drag` for the press, motion and release. `SegmentedTrack` provides a single-focus continuous track with tap, snap, RTL-aware arrows, Home, End and keyboard activation. For a discrete group use `SegmentedGroup` and call `Segment()` in label order inside `Track.Children`.

## Toolbar and navigation

```go
active := ui.NewSignal("rect")
tb := behaviors.Toolbar(behaviors.ToolbarOptions{Label: "Annotation Tools"})
tb.Root.Key("tools").Style(s.Gap(4)).Children(func() {
    tb.Toggle("Rectangle", func() bool { return active.Get() == "rect" },
        behaviors.ToolbarItemOptions{Tooltip: "Rectangle"}).
        Key("rect").Style(s.Width(28), s.Height(28)).
        OnClick(func() { active.Set("rect") })
})
```

- `Toolbar` provides a roving `RoleToolbar` with `Button`, `Toggle` and `RadioItem` builders. The first focusable item is the initial Tab entry in MyGo 1.0.
- `NavList(selected, count, opts)` exposes a tab list and labeled `Item(index, label)` buttons. It supports directional selection, Home and End while focus is in the list. An editor inside it retains editing keys. Enable `Wrap` for looping.
- `RadioGroup` provides roving radio items with a single Tab stop, checked-item entry and Home/End. Pass a binding to `Item(label, active, opts)` for live selection.
- `PlaceFloating` is pure geometry for anchored panels, including side flips, viewport margins and RTL alignment. For a MyGo popup, prefer `ui.Placement`.
- `OnDismiss(surface, opts, close)` registers outside press and Escape for a mounted overlay. Use it while the overlay is present.

Keep persistent actions in stable slots as labels or icons change. If a focused action disappears, move focus to a named enabled neighbor and verify the next key press.
