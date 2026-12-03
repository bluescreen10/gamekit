---
title: Layout
weight: 3
---

GameKit layouts arrange native widgets in logical pixels. A `LayoutSpec`
describes the arrangement, and `Window.CreateLayout` creates the native
container.

## Rows and columns

`ui.Row` places items horizontally. `ui.Column` places them vertically.

```go
form, err := window.CreateLayout(
	ui.Column(
		ui.Item(title),
		ui.Item(editor).Grow(1),
		ui.Item(actions),
	).
		WithPadding(ui.UniformInsets(16)).
		WithGap(12),
)
```

The layout keeps the order of its items. Nested layouts build more complex
interfaces without manual coordinate calculations.

## Padding, gaps, and margins

- **Padding** is space between the layout's edge and its children.
- **Gap** is space between adjacent layout items.
- **Margin** is space reserved around an individual widget.

Use layout padding and gaps for the normal rhythm of a screen. Use widget
margins for an exception tied to one control.

## Preferred size

Each widget reports a preferred size that fits its native content. An item with
no growth normally receives that size along the layout's primary axis.

Text, fonts, platform conventions, and localization can change preferred
sizes. Avoid hard-coding widths that assume a particular platform or language.

## Growth

Growth distributes space left after preferred sizes, gaps, and padding:

```go
ui.Row(
	ui.Item(sidebar),
	ui.Item(viewport).Grow(1),
)
```

When several items grow, their weights determine their shares:

```go
ui.Row(
	ui.Item(left).Grow(1),
	ui.Item(right).Grow(2),
)
```

Here `right` receives twice the remaining space received by `left`.

## Spacers

A spacer occupies flexible empty space. It is useful for pushing controls to
an edge:

```go
ui.Row(
	ui.Item(status),
	ui.Space().Grow(1),
	ui.Item(cancel),
	ui.Item(save),
)
```

## Alignment

Alignment controls the cross axis. In a row, it controls vertical placement;
in a column, it controls horizontal placement.

- `AlignStretch` fills the available cross-axis space.
- `AlignStart` places the item at the leading edge.
- `AlignCenter` centers it.
- `AlignEnd` places it at the trailing edge.

Stretch is the default and is usually correct for containers and viewports.

## Minimum and maximum sizes

The layout respects constraints from both the item and its widget. Minimum
sizes protect usable content when a window shrinks. A zero maximum dimension
means there is no maximum in that dimension.

If there is not enough room for every preferred size, the layout shrinks items
toward their minimum sizes. Applications should still choose a useful minimum
window size for interfaces that cannot reasonably collapse further.

## Nested layouts

A typical application shell combines a column and row:

```go
body, err := window.CreateLayout(ui.Row(
	ui.Item(navigation),
	ui.Item(viewport).Grow(1),
))
if err != nil {
	return err
}

root, err := window.CreateLayout(ui.Column(
	ui.Item(toolbar),
	ui.Item(body).Grow(1),
	ui.Item(statusBar),
))
```

The growing body receives the height not used by the toolbar and status bar;
the viewport then receives the width not used by navigation.

## Updating a layout

`Layout.SetSpec` replaces a layout's arrangement. Use it when application state
changes the visible controls or their order. Children removed from the spec are
detached but remain open, so they can be reused.

## Specialized layouts

Rows and columns should be the default. Use specialized containers when the
interaction calls for them:

- Grid for explicit rows and columns.
- Flow for wrapping items as space changes.
- Form for label-and-field relationships and validation.
- Overlay for layered content.
- Split view for user-adjustable panes.
- Docking layout for editor-style regions.

The [controls guide](controls.md) describes the higher-level containers that
also participate in layout.
