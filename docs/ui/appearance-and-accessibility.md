---
title: Appearance and accessibility
weight: 5
---

Native controls inherit platform behavior, but applications are still
responsible for clear presentation and accessible semantics.

## Themes

`ThemeSystem` follows the user's current appearance. Prefer it unless the
application has a strong reason to force light or dark content.

The resolved theme may change while the application runs. Use
`OnThemeChange` when custom rendering, icons, or other application-owned
content must respond.

## System preferences

`SystemPreferences` reports the resolved theme, contrast and motion
preferences, transparency preference, accent color, locale, and text direction.
Respect these preferences in custom drawing and animation.

## Widget styles

`WidgetStyle` can set properties such as fonts and colors. Native toolkits do
not expose identical styling capabilities, so use styling to reinforce the
interface rather than to reproduce pixel-identical controls across platforms.

Semantic colors adapt better than fixed colors to light, dark, and
high-contrast appearances. Check contrast whenever foreground and background
colors are both customized.

## Accessible metadata

Controls already expose their native role. Add `Accessibility` metadata when
the visible content does not provide an adequate name, description, value, or
relationship.

```go
if err := result.SetAccessibility(ui.Accessibility{
	Name: "Calculation result",
	Live: ui.LivePolite,
}); err != nil {
	return err
}
```

Live regions announce important content changes without moving focus. Use them
for results and status changes, not for every update.

## Keyboard and focus

Every action should be reachable without a pointer. Keep focus order logical,
show visible focus, and avoid moving focus unexpectedly. Keyboard shortcuts
supplement controls; they do not replace accessible controls.

## Testing

Test with:

- Keyboard navigation only.
- The platform screen reader.
- Light, dark, and high-contrast appearances.
- Increased text size where the platform provides it.
- Reduced motion and reduced transparency.
- Long translated text and right-to-left layout.

The accessibility tree is available through the window for diagnostics and
automated verification.
