---
title: Core concepts
weight: 3
---

These rules apply across the UI and GPU packages.

## The application thread

Native UI systems expect window creation and event dispatch to happen on the
platform UI thread. Call `runtime.LockOSThread` at the beginning of `main`, then
create windows and poll their events from that thread.

Long-running work should happen elsewhere. Send its results back to application
state and update the UI without blocking event polling.

## Ownership and lifetime

A window owns the widgets, menus, dialogs, and canvases it creates. Closing the
window releases those objects. Individual objects can be closed earlier when
they are no longer needed.

GPU resources have explicit lifetimes. Keep the fence that `Submit` returns.
Call `Wait(fence)` before you reuse or destroy resources that the submission uses.
Wait on every submitted fence before backend shutdown. `Present` waits for its own work before it returns.

## Events and subscriptions

Methods beginning with `On` install event handlers and return an `Unsubscribe`
function. Keep that function when a shorter-lived part of the application owns
the subscription.

```go
unsubscribe := button.OnClick(func() {
	// Update application state.
})
defer unsubscribe()
```

Calling an unsubscribe function more than once is safe.

## Logical and physical pixels

Window and widget geometry uses logical pixels. Logical pixels keep UI sizes
consistent across normal and high-density displays.

GPU framebuffer sizes use physical pixels. Do not use `Window.Size` as a
swapchain size; use the drawable's `FramebufferSize` and update the swapchain
when that size changes.

## Errors and platform differences

GameKit presents one interface across Cocoa, Win32, and GTK, but operating
systems do not provide identical behavior. An operation can return an error
wrapping `ui.ErrNotSupported` when a platform cannot implement it.

Handle unsupported optional features without preventing the rest of the
application from running. The [platform guide](../platforms/_index.md) records known
differences that affect application design.
