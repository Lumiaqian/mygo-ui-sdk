# Tahoe content windows and floating controls

Import `github.com/Lumiaqian/mygo-ui-sdk/tahoe` for styled native controls. Use `behaviors` for application-specific drawing that needs keyboard, drag or accessibility semantics.

Wrap the view in `tahoe.WithTheme(c, cfg, func(){ ... })`. Pass the real window or nil to ContentPanel. PanelHeader consumes native title-bar insets. Place Card and TextInput on content surfaces. Use FloatingCapsule or GlassGroup for floating controls and Primary.Button for a solid affirmative action.

Pass state pointers to Switch and TextInput. Assign the result of Segmented only when it is nonnegative. Supply a distinct group ID and a meaningful accessible label. Icon accepts an SF Symbol name and a caller-owned SVG fallback. For deterministic artwork across systems, use Config{SVGOnly: true} and supply the SVG. The default tries the native symbol even in a macOS Tester.

Use the runnable examples/tahoe view and its headless test for keyboard, theme, direction, first-screen and snapshot checks.

Use Switch, Segmented and CompactSegmented for draggable lenses. Keep their labels localized and allow each track its intrinsic width. Segmented controls return the new index on change and -1 otherwise. Use MediaGlass on an existing media overlay element or MediaPill for a caption. Both adapt automatically to reduced transparency and increased contrast.
