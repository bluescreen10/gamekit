---
title: Help and troubleshooting
weight: 11
---

## No UI backend is registered

Import the platform default for its side effect:

```go
import _ "github.com/bluescreen10/gamekit/ui/default"
```

Most applications should not call backend registration functions themselves.

## The window is unresponsive

Confirm that the application polls events regularly and that event handlers do
not perform long-running work. Keep native UI work on the locked application
thread.

## A control is clipped

Avoid hard-coded sizes based on one platform. Check the widget's preferred and
minimum sizes, layout growth, window minimum size, margins, gaps, and padding.

## Pointer coordinates do not match rendering

Pointer coordinates are logical pixels; GPU framebuffer coordinates are
physical pixels. Scale using the current canvas bounds and framebuffer size.

## The swapchain is the wrong size

Create and resize it from `FramebufferSize`, not the logical window size.
Recheck the size after the window moves between displays.

## Rendering is stale or corrupted

Check synchronization between every producer and consumer. Common missing
barriers occur after uploads, compute writes, render-to-texture passes, and
indirect-argument generation.

Also confirm that resources remain alive until the fence for their last use is
complete.

## A platform feature is unavailable

Check whether the error wraps `ui.ErrNotSupported`. Some services also require
application packaging, permissions, or a desktop service outside GameKit.

## Build failures

Check the platform requirements:

- cgo is enabled.
- A supported C compiler is installed.
- GTK 4 development files are installed on Linux.
- Vulkan headers and a loader are installed for Vulkan builds.
- The target OS satisfies the Metal backend's minimum version.

For exact types and methods, use the
[API reference](https://pkg.go.dev/github.com/bluescreen10/gamekit).
