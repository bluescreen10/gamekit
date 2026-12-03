---
title: Canvas
weight: 7
---

A canvas is a native region reserved for custom or GPU-rendered content. Use it
for viewports, timelines, node editors, previews, and other interactions that
native controls do not provide.

## Canvas versus a window

Render to the whole window for a traditional game. Use a canvas when rendered
content should sit beside native controls in a tool or editor.

Both windows and canvases implement `ui.Drawable`, so a GPU backend can create
a presentation surface from either one.

## Size and scaling

Canvas bounds are expressed in logical pixels. `FramebufferSize` returns the
physical size needed by the swapchain. Recreate or resize framebuffer-dependent
GPU resources when the framebuffer size changes.

## Input

A canvas receives pointer activity that begins over it and keyboard input while
it has focus. The owning window also observes canvas input, with window
handlers running first.

Use canvas-local coordinates for picking and tools. Convert them to framebuffer
coordinates when sampling rendered buffers on a high-density display.

## Frame requests and occlusion

Frame requests tell the application that content needs redrawing. Occlusion
events allow expensive rendering to pause while content cannot be seen.

An interactive renderer may draw continuously, while a document-style preview
may render only after state, size, or exposure changes.

Continue with [UI and GPU together](../ui-and-gpu/_index.md) for the complete
integration model.
