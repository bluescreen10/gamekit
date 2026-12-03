---
title: GPU
weight: 6
---

The `gpu` package is a thin rendering hardware interface over Vulkan and Metal.
It follows a bindless, GPU-driven design rather than reproducing the state and
descriptor model of either native API.

## The short version

- Buffers expose GPU addresses.
- Sampled textures and samplers live in global bindless heaps.
- Each draw or dispatch carries a small block of root data.
- Shaders fetch geometry and other data through addresses.
- Rendering uses dynamic attachment sets rather than persistent render-pass
  objects.
- Synchronization uses explicit producer and consumer stages.

Read [Model and resources](model-and-resources.md) before porting a renderer built
around descriptor sets or traditional vertex-buffer bindings.

## In this section

- [Model and resources](model-and-resources.md)
- [Shaders and pipelines](shaders-and-pipelines.md)
- [Commands and synchronization](commands-and-synchronization.md)
- [Presentation](presentation.md)

The complete symbol reference is available in the
[`gpu` package documentation](https://pkg.go.dev/github.com/bluescreen10/gamekit/gpu).
