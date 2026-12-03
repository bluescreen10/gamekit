---
title: UI and GPU together
weight: 7
---

GameKit can render into an entire native window or into a canvas placed beside
native controls. The second shape is useful for editors, profilers, asset
browsers, and other graphical tools.

## Choose the drawable

Pass a window to the GPU backend when rendering should cover the whole content
area. Create a `ui.Canvas` when rendered content belongs inside a native
layout.

Both implement `ui.Drawable`, which provides the native surface information and
physical framebuffer size needed by the GPU backend.

## A typical editor layout

```text
+------------------------------------------------------+
| menu / toolbar                                       |
+----------------+-------------------------------------+
| hierarchy      | GPU canvas                          |
|                |                                     |
|                |                                     |
+----------------+-------------------------------------+
| status                                               |
+------------------------------------------------------+
```

The native layout owns the toolbar, hierarchy, canvas, and status controls. The
GPU renderer owns the canvas surface, swapchain, and size-dependent render
targets.

## Application loop

A straightforward loop is:

1. Poll UI events.
2. Apply completed application-state changes.
3. Read the drawable's framebuffer size.
4. Resize the swapchain and attachments when necessary.
5. Update per-frame GPU data.
6. Record and present the frame.

Event handlers should update application state rather than performing expensive
rendering directly. This keeps input responsive and gives the renderer one
consistent snapshot for each frame.

## Logical and physical coordinates

Pointer positions over a canvas are logical pixels. Render targets are physical
pixels. Picking and viewport math must account for the ratio between canvas
bounds and framebuffer size.

Do not assume that ratio is constant for the life of a window; it can change
when the window moves between displays.

## Resize handling

Resize the swapchain from `FramebufferSize`, then recreate depth, MSAA, and
other framebuffer-sized resources. Avoid rebuilding size-independent textures,
meshes, samplers, or pipelines.

Zero-sized and occluded canvases should pause presentation until they become
drawable again.

## Render on demand or continuously

Games normally render continuously. Tools can often render only when the
document, camera, animation, exposure, or canvas size changes. Canvas frame
requests and occlusion events help implement an on-demand renderer without
missing native redraws.

## Multiple canvases

Each canvas has its own surface and swapchain. They can share the same GPU
backend and device resources. Keep per-surface presentation state separate from
shared renderer state.
