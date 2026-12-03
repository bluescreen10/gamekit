---
title: Dialogs and platform services
weight: 6
---

GameKit exposes common operating-system services through the window that owns
their interaction.

## File dialogs

Use `OpenFile`, `OpenFiles`, `SaveFile`, and `SelectDirectory` instead of
building a file browser from widgets. File filters help the native dialog show
appropriate formats without preventing users from reaching other files when
the application permits them.

Dialog methods accept a `context.Context`. Cancel the context when the owning
operation or window is no longer valid.

## Messages

Alerts communicate information, confirmations ask the user to choose between
actions, and prompts request short input. Use destructive action styling for
irreversible operations and write button labels that describe the action.

## Menus and commands

Actions provide stable IDs, labels, shortcuts, enabled state, and checked
state. The same application command can appear in a menu, toolbar, context
menu, or command palette.

Keep command behavior in application code rather than duplicating it in every
surface that invokes the command.

## Clipboard

The clipboard can carry text, images, files, and custom MIME data. Include a
plain representation when possible so other applications can use the copied
content.

## Notifications

Notifications require user authorization on platforms that enforce it. Ask for
permission in response to a feature the user enables, not during startup with
no explanation.

Notifications can contain actions and can be delivered later. Handle
activation events even when no application window is currently focused.

## System integration

Other services include:

- System tray or menu-bar status items.
- Recent documents and file associations.
- Opening URLs and revealing files.
- Printing application content.
- Sharing text, files, and images.
- Application activation, reopen, and quit requests.

Some integrations require packaging metadata such as an application identity,
bundle identifier, declared file types, or notification permissions. See the
[platform guide](../platforms/_index.md) before distributing the application.
