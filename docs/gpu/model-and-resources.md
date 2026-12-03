---
title: GPU model and resources
weight: 1
---

GameKit reduces the renderer-facing API to GPU memory, bindless resources,
pipelines, commands, and synchronization.

## Backend lifetime

A GPU backend represents one device and its queues. Import `gpu/default` for
its side effect to register the backend of the platform: Metal on macOS and
Vulkan on Linux and Windows. Then create the backend and initialize it:

```go
import (
	"github.com/bluescreen10/gamekit/gpu"
	_ "github.com/bluescreen10/gamekit/gpu/default"
)

backend, err := gpu.New(nil)
if err != nil {
	return err
}
if err := backend.Init(); err != nil {
	return err
}
defer backend.Destroy()
```

Initialize the backend before you create resources. Destroy each resource, and
then the backend, after the GPU has finished its last use of them. Resource
creation and destruction must follow the serialization requirements of the
selected backend.

On macOS, the `gamekit_vulkan` build tag makes Vulkan the default. To select a
backend by name, set `gpu.Config.Backend`. Most renderer code should depend
only on `gpu.Backend`.

## Buffers and device addresses

`Alloc` creates either host-visible or device-only memory:

- `MemoryHost` is persistently mapped. Its buffer has a CPU pointer and a GPU
  address and is suited to frequently updated data.
- `MemoryDevice` lives only on the GPU. Upload its contents with copy commands.

A shader receives buffer addresses through root data or through another GPU
structure. There is no descriptor binding for an ordinary buffer.

Use `Buffer.Write` for checked writes to host-visible allocations. Plan an
allocation strategy rather than creating a separate allocation for every small
piece of transient data.

## Root data

Every draw and dispatch accepts a byte slice copied into the command. It should
contain the small, immediately needed values for that operation, commonly a
device address, texture index, transform index, or material index.

The maximum size varies by backend and driver. Query `MaxDataSize`; put
larger data in a buffer and pass its address instead.

## Bindless textures

A texture created with sampled usage receives an index in the global texture
heap. Shaders use that index to sample it. Texture views provide additional
indices for selected mips, layers, or dimensions of the same storage.

Texture usage describes every intended operation:

- Sampling in shaders.
- Storage-image reads and writes.
- Color rendering.
- Depth and stencil rendering.
- Copies.
- Transient attachment use.

Choose formats from `SupportedFormats` when content must work across backends.

## Samplers

Samplers also live in a bindless heap. Their descriptors control minification,
magnification, mip filtering, address modes, comparison, and anisotropy. A
shader receives the sampler index independently from the texture index.

## Lifetime

Destroy textures, samplers, pipelines, and buffers explicitly. A submitted
command can continue using a resource after the CPU finishes recording it, so
wait for the appropriate fence before reuse or destruction.
