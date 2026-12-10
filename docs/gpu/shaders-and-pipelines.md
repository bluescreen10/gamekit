---
title: Shaders and pipelines
weight: 2
---

GameKit shaders use a small root-data block, GPU buffer addresses, and bindless
texture and sampler indices. The source language and compiled artifact depend
on the GPU backend.

## Shader artifacts

Vulkan consumes SPIR-V. Metal consumes the artifact supported by the Metal
backend, such as compiled Metal shader code. Keep shader compilation in the
build or asset pipeline instead of compiling unchanged shaders every time the
application starts.

Platform-specific shader entry points should implement the same logical data
contract. Keeping shared structure definitions or generated offsets prevents
Go and shader layouts from drifting apart.

## Root-data contract

Design one small structure per draw or dispatch. It commonly contains an
address pointing to a larger structure:

```go
type drawData struct {
	SceneAddress uint64
	Material     uint32
	Transform    uint32
}
```

Convert the value to bytes when recording the command. Anything conditional or
large belongs behind an address rather than directly in root data.

## Graphics pipelines

A graphics pipeline combines vertex and fragment shaders with state that
affects pipeline compilation:

- Primitive topology.
- Color and depth formats.
- Sample count.
- Culling and front-face orientation.
- Depth testing and writes.
- Per-target blending.

Viewport, scissor, depth bias, and similar frequently changed values are
dynamic command state. Every render pass starts with a viewport and scissor
that cover its attachments.

Shaders load vertex data from addresses. GameKit therefore has no vertex input
layout or vertex-buffer binding. Indexed drawing still supplies an index buffer
because index fetch is fixed-function hardware behavior.

## Compute pipelines

A compute pipeline contains the compute shader, entry point, specialization
constants, and label. Dispatch dimensions are workgroup counts; the local
workgroup size belongs to the shader.

## Specialization constants

Specialization constants create optimized pipeline variants from one shader.
They are fixed for the life of the pipeline, allowing the compiler to eliminate
unused branches. Use them for a small number of meaningful variants rather
than values that change every frame.
