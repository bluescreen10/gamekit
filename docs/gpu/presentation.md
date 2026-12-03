---
title: Presentation
weight: 4
---

Presentation connects a `ui.Drawable`—a window or canvas—to the GPU backend.

## Surface and swapchain

Create a surface from the drawable, inspect its supported swapchain formats,
and create a swapchain using the drawable's physical framebuffer size.

An sRGB swapchain format is usually appropriate when shaders produce linear
color. Query the surface rather than assuming a particular format is available.

## Frame sequence

An on-screen frame follows this sequence:

1. Poll application events.
2. Read the current framebuffer size.
3. Resize the swapchain if that size changed.
4. Acquire the next swapchain texture and synchronization fence.
5. Begin a command buffer.
6. Render into the acquired texture.
7. Present the command buffer through the swapchain.

Do not render with a zero framebuffer size. A minimized or temporarily hidden
surface may have no drawable area.

## Present modes

- VSync waits for display refresh and avoids tearing.
- Immediate presents as soon as possible and may tear.
- Mailbox presents the newest completed frame at refresh time where supported.

VSync is the portable default. Other modes can fall back when a platform does
not provide the requested behavior.

## Resizing

Window geometry is logical, while the swapchain size is physical. Always resize
from `FramebufferSize`, including when the window moves between displays with
different scale factors.

Resize depth buffers, MSAA attachments, and other size-dependent resources with
the swapchain.

## Multiple surfaces

One GPU backend can present to multiple windows or canvases. Give each surface
its own swapchain and size-dependent resources while sharing device resources
such as pipelines, meshes, and textures.

See [UI and GPU together](../ui-and-gpu/_index.md) for application-loop structure.
