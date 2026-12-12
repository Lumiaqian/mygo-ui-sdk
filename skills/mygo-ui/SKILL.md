---
name: mygo-ui
description: Builds accessible, keyboard-navigable native interfaces with MyGo 1.0 retained views, signals and style attributes, plus Tahoe components and layout audits from github.com/Lumiaqian/mygo-ui-sdk.
---

# Build native UI with MyGo and mygo-ui-sdk

Use `github.com/egoist/mygo/ui` and `github.com/egoist/mygo/style` from the project's pinned module. These examples use MyGo `v1.0.0-beta.11`. Read the fixed version's migration guide when upgrading an older project.

## Read first

- [Index and fixed version references](llms.txt)
- [Tahoe title bars, controls, settings and glass](references/tahoe.md)
- [Bases and roles](references/bases-and-roles.md)
- [Custom gestures and navigation](references/behaviors.md)
- [State, keys and focus](references/state-and-keys.md)
- [Testing and clipping](references/testing-and-a11y.md)
- [Localization and menus](references/localization-and-menus.md)

## Rules

1. Use a built-in widget, a `*Base`, or an SDK behavior for input. A raw box with `OnClick` needs keyboard and accessibility semantics that a button already provides.
2. Name interactive controls. Use visible text or a localized `Label`, and report changing values with `Value`, `Checked` or `AccessSelected`. Keep keys stable and separate.
3. Build the retained tree with `func()`. Use signals for mutable state, style bindings for reactive properties and handlers for user input.
4. Use `ui.Show`, `ui.For` and `ui.Dynamic` when state changes the mounted tree. Bind list rows by stable model identity.
5. Respect native focus order. MyGo 1.0 toolbars enter at the first control or the last focused one. Radio groups and segmented/tab lists prioritize the selected item.
6. Keep retained elements and signals on the UI thread. Capture window services before starting a goroutine, then post mutations back to its UI thread.
7. Exercise pointer and keyboard paths in `ui.Tester`. Run `uitest.AssertAgentReady` and verify theme and direction parity where the layout or styling changes.
8. Always verify English at 150% `TextScale` and the minimum window size with `uitest.AssertNoClip` and screenshots. Use a responsive matrix for supported locales and accessibility preferences, then validate native window behavior separately.
