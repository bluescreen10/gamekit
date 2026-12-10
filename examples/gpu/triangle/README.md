# GameKit triangle

This example draws one triangle into a native window with the `gpu` package.
It is the smallest complete program that renders and presents a frame, written
as one `main` function that reads from top to bottom, and the starting point
for the other GPU examples.

Run it:

```sh
go run ./examples/gpu/triangle
```

On macOS it uses Metal. On Linux and Windows it uses Vulkan, which needs a
Vulkan driver; Linux also needs the GTK 4 development files. To use Vulkan on
macOS, build with `-tags gamekit_vulkan`.

## What it shows

- Creating the default GPU backend with `gpu.New` and `Init`.
- Turning a `ui.Window` into a surface, and creating a swapchain at the
  window's framebuffer size, in the backend's default format.
- A graphics pipeline with no vertex layout. The vertex shader reads the
  vertices through the device address of a buffer.
- Root data: the draw's only argument is the 8-byte address of the vertex
  buffer.
- The frame sequence: poll events, resize the swapchain when the framebuffer
  size changes, acquire a backbuffer, record a render pass, and present.
- Skipping frames while the window is minimized.

## Shaders

The shaders are written once in GLSL, in `shaders/`. The repository's shader
generator compiles each one to SPIR-V for Vulkan and to a Metal library, and
the program embeds the variant for the backend that `gpu/default` selects on
its platform. After changing a shader, regenerate both variants on macOS with
the Vulkan SDK tools and Xcode installed:

```sh
go generate ./examples/gpu/triangle
```

Clip space follows the Vulkan convention, with y pointing down. The Metal
variant is compiled to match, so one set of vertex positions works on both.
