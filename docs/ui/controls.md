---
title: Controls
weight: 4
---

GameKit exposes native controls through interfaces in the `ui` package. This
page groups them by purpose. The API reference lists every constructor and
option.

## Display and actions

Use labels for ordinary text, buttons for actions, links for navigation, and
separators to divide related regions. Images and icons can communicate state,
but important actions should also have accessible names.

## Text and numeric input

- `TextField` accepts a single line of text.
- `TextArea` accepts longer or multiline text.
- `PasswordField` protects secret input.
- `SearchField` provides search-specific behavior and suggestions.
- `NumberField` constrains numeric input.
- `Stepper` changes a value by fixed increments.

Use the input-purpose and validation options appropriate to the data. Handle
text through change and submit events rather than interpreting physical key
presses.

## Choices and values

Check boxes represent independent choices. Radio groups and selects choose one
item from a set. Switches represent an immediately applied on/off state, while
toggle and segmented controls work well for modes or compact choices.

Sliders, range sliders, and dials are useful when relative adjustment matters
more than typing an exact value.

## Progress and feedback

Progress bars show determinate or indeterminate work. Activity indicators show
that work is ongoing when a numeric value is unavailable. Info bars, inline
validation, empty states, badges, and toasts communicate status at different
levels of prominence.

Feedback should not depend on color alone. Provide text and appropriate
accessibility metadata.

## Containers and navigation

Tabs, scroll views, sections, accordions, group boxes, split views, drawers,
and popovers organize other widgets. Navigation lists, breadcrumbs, and
pagination help users move through application content.

Prefer familiar native navigation patterns over creating custom behavior from
generic buttons.

## Data views

Lists, tables, trees, and collections display repeated data. Their options
describe items, selection behavior, and activation. Give each item a stable ID
so selection can survive sorting or data replacement.

Large data sets may need application-level paging or incremental loading. Do
not assume that replacing all rows is inexpensive on every platform.

## Rich content

GameKit provides image, icon, SVG, rich-text, Markdown, animated-image, video,
and web content controls. These use native capabilities where available, so
supported formats and exact rendering may differ by platform.

## Picking a control

Choose controls based on the user's task, not visual resemblance. In
particular:

- Use a button for an action and a switch for persistent on/off state.
- Use a select for a compact single choice and a list when choices should stay
  visible.
- Use a text field for text and key events for commands.
- Use a canvas only when native controls cannot express the interaction.
