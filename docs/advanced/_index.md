---
title: Advanced topics
weight: 11
---

The material in this section is for framework integrators and contributors.
Ordinary applications do not need to understand backend registration or
implement a native toolkit adapter.

## Selecting a non-default UI backend

Applications with a platform-specific requirement can import a backend package
directly and select its registered name through `ui.Config`. Prefer `ui/default`
for normal cross-platform applications.

## UI backend registration

A backend package registers a `ui.BackendFactory` under a stable name. A
platform-selection package can make that name the default. Registration is
normally performed from the backend package's initialization code so
application code only needs an import.

## Implementing another UI toolkit

A UI backend must implement the common contracts for:

- Window lifecycle and event dispatch.
- Widget creation, ownership, and destruction.
- Layout and native preferred sizes.
- Keyboard, text, pointer, and other input.
- Accessibility roles, state, actions, and notifications.
- Dialogs and platform services.
- Native surface targets for GPU presentation.

Unsupported behavior must follow the common error contract rather than failing
silently. Backend conformance tests should verify behavior shared across Cocoa,
Win32, and GTK.

## Native surface integration

Windows and canvases expose a `gpu.NativeSurface` through the drawable
interface. A GPU backend translates the native handle into its presentation
surface. Application code should pass the drawable to `CreateSurface` rather
than interpreting the native handle itself.

## Implementing a GPU backend

A GPU backend implements resource creation, bindless indexing, command
recording, synchronization, queries, and presentation while preserving the
semantics of `gpu.Backend` and `gpu.CommandBuffer`.

The implementation must also define its shader artifact and root-data ABI.
Backend-specific capabilities should be queried rather than exposed as
application-visible native objects.

## Conformance and platform testing

Backend work should be tested at three levels:

1. Shared contract tests for backend-neutral behavior.
2. Native tests for toolkit and graphics integration.
3. Interactive examples for behavior that automation cannot fully assess.

These pages should expand with contributor instructions as the Cocoa, Win32,
and GTK implementations evolve.
