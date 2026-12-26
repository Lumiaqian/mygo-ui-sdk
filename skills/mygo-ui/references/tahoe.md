# Tahoe content windows and floating controls

Scope each window's `ui.View` with `tahoe.WithTheme(cfg, build)`, including toast windows and independent HUDs, so app appearance and accent carry over. Pass the native window to `ContentPanel` or use nil in a tester. Use `ApplyContentWindow` for an opaque backing, or `ApplyWindow` for a floating glass window.

For preferences that change while a window is mounted, keep a `*ui.Signal[tahoe.Config]` and call `tahoe.WithThemeFunc(cfg.Get, build)`. Its scope updates appearance, accent and the glass for `GlassPanel`, `FloatingCapsule` and `GlassGroup`. Call `ApplyWindow` or `ApplyContentWindow` when the native backing or traffic-light appearance also needs to follow a setting.

## Title and settings layout

- Put `PanelHeader` first inside `ContentPanel`. Move horizontal and bottom content padding below the header. Native traffic-light insets are reported relative to the whole content window.
- `PanelHeaderWith(HeaderOptions{Align: HeaderLeading, ...})` places a compact heading after the native controls. Default `HeaderCenter` centers the title and icon geometrically, while holding room for the right accessory. The title can switch to leading alignment and uses `s.SingleLine(true)` for an ellipsis. Use the same attribute on other labels that must truncate in one line. `s.NoWrap(true)` leaves overlong lines unbroken. Keep the accessory compact enough to fit between the native insets.
- Compose `ScrollBody` between the title and fixed footer. Its 18-point content gutter keeps the scroll indicator outside cards, and its content bottom has 16 points of space. `SettingsSection` places hairlines between its rows. `FormRow` uses a leading label and trailing control at wider sizes, and keeps the same control mounted when the row stacks.
- In equal-width rows of cards, set `s.Grow(1)`, `s.Basis(0)` and `s.MinWidth(0)` on the cards. Use a larger minimum window or a stacking layout when the children need it.

## Controls and materials

- Use `TextSize` for an explicit metric read at build time. Bind custom text sizes, heights and radii to preferences if they must change while mounted. Let a row containing text-scaled controls grow in height. Avoid a fixed 24-, 26-, or 28-point row for a text-scaled `PillButton` or other growing control. Compute capsule radius from its height.
- `SegmentedControl` uses a signal, stable `Key` and localized `Label`. Set `AccentSelection: true` to emphasize the current section with the scoped accent and contrasting text. Supply `FillWidth` for a full lane or `MaxWidth` for a point cap. The control reduces padding, sizes segments proportionally and ellipsizes when needed. Retain full accessible option labels and verify short English and translated options at 150%.
- For a segmented control on its own row beneath a heading, set `FillWidth: true` to use the card's inner width and reserve `MaxWidth` for an intentional point cap. Keep controls beside a `FormRow` label content-sized and aligned to the trailing edge when inline.
- `Select` uses a signal and the current label as its value. Use it for a Tahoe menu with a 6-point offset and filled highlight. Its arrow follows the window's text scale while mounted. For custom `SelectBase` styling, preserve its own item identity and handlers. `sel.Item(value)` wires focus, hover and selection. Leave its key intact and keep your stable key on the trigger or enclosing component. Applying `ActiveChipChrome` to menu items would put a hard border around their highlight.
- `tahoe.Primary.Button(...).OnClick(...)` is the affirmative action. `StatusBadge` scales capsule geometry and adds a high-contrast rim. `IconToolControl` grows to a 34-point maximum.
- Use `GroupedList` for variable-height settings with a shared background. Nil callbacks skip optional rows and dividers. DividerStart and DividerEnd follow layout direction.
- Use `SwitchWithContent` for a custom label or subtitle. Give the switch a localized accessible name and keep the content non-interactive.
- `Switch` and the segmented lens are pointer-driven while dragging and spring to the selection after release. Verify the idle white switch knob, the dark selected segment, and reduced-transparency or reduced-motion variants.
- `GlassGroup` makes independent panes. Place controls that already draw their own chrome directly in a row. MyGo's `glass.Group{Merge: 0}` enables blending, while negative `Merge` keeps panes separate. Use `FloatingCapsule` for floating tool chrome and `MediaGlass` or `MediaPill` over media. Light `Clear` capsules use a 0.44 tint and a subtle top highlight to support text over a dark backdrop.
- `Icon` supports a native SF Symbol plus SVG fallback. Use `Config{SVGOnly: true}` and actual fallback artwork for portable captures. `Icon` reads `SVGOnly` when it is built.
