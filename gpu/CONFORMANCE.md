# GPU conformance suite

The tests in this directory use the public `gpu` API. They execute real shaders and check CPU-visible results.
They do not inspect Metal or Vulkan resource registries. Keep those implementation details outside this suite when resource implementations change.

## Run the suite

The suite imports `gpu/default` once. That package registers Metal on macOS and Vulkan on Linux and Windows.
Without cgo, it registers no backend. On macOS, `-tags gamekit_vulkan` also registers Vulkan and gives it priority over Metal.
Explicit selection can still use either backend in that build.

Select a backend explicitly for a conformance run. A missing backend or a failed device initialization then fails the tests.
Without an explicit selection, hardware tests skip when no backend or device is available.

```sh
# Native Metal, with API validation.
GAMEKIT_GPU_BACKEND=metal MTL_DEBUG_LAYER=1 go test ./gpu -count=1

# Vulkan on Linux or Windows, with the required Vulkan headers and runtime.
GAMEKIT_GPU_BACKEND=vulkan go test ./gpu -count=1

# Vulkan on macOS. Select a compatible ICD with VK_DRIVER_FILES if necessary.
GAMEKIT_GPU_BACKEND=vulkan go test -tags gamekit_vulkan ./gpu -count=1

# Detect state leakage and test-order dependencies.
GAMEKIT_GPU_BACKEND=metal go test ./gpu -count=5 -shuffle=on

# Inspect Vulkan API validation, when the validation layer is installed.
# Keep -v: go test otherwise hides diagnostics from tests whose assertions pass.
GAMEKIT_GPU_BACKEND=vulkan VK_INSTANCE_LAYERS=VK_LAYER_KHRONOS_validation \
  go test ./gpu -count=1 -v

# CPU-only contract and registry tests. Do not set GAMEKIT_GPU_BACKEND.
CGO_ENABLED=0 go test ./gpu -count=1
```

Each process tests one backend. Run separate processes for Metal and Vulkan.
The test harness initializes the selected backend once and releases it after the suite.
Tests are serial because backend resource access and command records require external synchronization.
Do not add `t.Parallel` without separate backend instances.

## Resource interfaces

`Buffer`, `Texture`, `Sampler`, `Pipeline`, `Swapchain`, `Fence`, and `QueryPool` are interfaces with backend-owned implementations.
Concrete objects contain their native handles and metadata. Backends have no resource IDs or lookup registries.
Creation and destruction remain on `Backend`.

Use `Buffer.Addr()`, `Buffer.Ptr()`, and `Buffer.Size()` instead of public fields.
Use `Texture.Index()` and `Sampler.Index()` for shader heap indices. `Buffer.Write` retains its bounds checks and empty-write behavior.

The zero value of every resource interface is nil. Check for nil before calling `IsValid` or any other resource method.
An absent resolve attachment or completion fence is nil. `CreateTimestampPool(0)` and unsupported timestamp pools return nil, not typed nil pointers.
Free, destroy, and wait operations accept nil. Timestamp commands with a nil pool do nothing.
Use resources only with the backend instance that created them.
Wait for GPU completion, then explicitly destroy each resource before the final `Backend.Destroy` call.
`Backend.Destroy` releases device-owned infrastructure, not caller-owned buffers, textures, samplers, pipelines, query pools, or swapchains.
`DestroySwapchain` releases its backbuffers. Do not destroy acquired backbuffer textures separately.
After destruction, only `IsValid` and repeated destruction calls are permitted. `IsValid` then returns false.
`Wait(fence)` waits for and retires one submission. Call it for every returned fence before backend shutdown.
`Present` waits for its own work. Backends do not retain collections of fences or live resources.
The in-memory backend also checks this ownership contract.

## Coverage

The suite combines the existing shader scenarios with focused contract tests.

| Contract | Checks |
| --- | --- |
| Backend registry | Lookup, explicit selection, priority, tie order, missing names; isolated subprocess |
| Device lifetime | Multiple users, final destruction, reinitialization, empty submissions |
| Buffers | Host/device mapping, device addresses, sizes, writes, bounds and integer overflow, guarded copies, offsets, independent lifetimes |
| Texture copies | Tight rows, upload offsets, guard bytes, 2D/array/cube/cube-array/3D, all allocated mips and layers, texture-to-texture copies |
| Texture formats | Advertised format list; R8, RG8, RGBA8, BGRA8, sRGB, R16F, RG32F, RGBA16, RGBA16F and RGBA32F byte copies; BC block copies for each mip, and BC7 sampling; depth/stencil classification |
| Texture views | Sampled mip/layer selection, independent bindless indices, view replacement, parent and sibling survival; storage-mip writes |
| Samplers | Nearest, min/mag linear, mip selection and interpolation, U/V clamp/repeat/mirror, comparison operations, sRGB decode |
| Shader pipelines | Compute and graphics, specialization by name/ID, defaults, undeclared constants, invalid values, workgroup-size requirements |
| Per-call data | Draw-data snapshots, 128-byte compute payloads, many distinct dispatches, maximum accepted data length, pipeline switches, nil draw data |
| Draw parameters | First vertex/index/instance, positive/negative base vertex, instance counts, both index widths, indirect offset/stride/multiple draws |
| Render passes | Clear/load/store retention, multiple color outputs, independent attachment blends/masks, depth-only and read-only depth |
| Raster state | Viewport/scissor intersection and changes, triangle lists/strips, front/back culling, winding selection, all depth comparisons, depth bias |
| Blending | Replacement, masks, source/destination alpha factors, add/subtract/reverse-subtract, min/max |
| Synchronization | Transfer/compute/graphics producer-consumer paths, in-pass barriers, explicit fence completion, repeated submissions |
| Multisampling | Color/depth resolve, later-pass resolve, per-sample shader reads, transient attachments |
| Timestamp queries | Reset/write/read, ordered results, finite positive period, pool reuse; skip if the device reports no support |
| Surface validation | Nil, unknown, unsupported and closed native targets return errors |

Tests check exact bytes, words, or pixels. Filtered and normalized color checks allow a small rounding tolerance.
Tests do not require specific handle values, heap-slot reuse, uninitialized contents, GPU durations, or allocation alignment beyond the API contract.
All new resource-owning helpers register cleanup. Tests wait for GPU completion before cleanup runs.

## Vulkan validation findings

The pixel and byte assertions pass on native Metal and on Vulkan through KosmicKrisp.
However, Vulkan API validation reports the following backend defects. Do not treat passing assertions as a clean validation run.
These validation findings are independent of the resource ownership changes. They remain unresolved.

| Test | Validation finding |
| --- | --- |
| `TestRenderBarrierPreservesAttachmentsAndState` | `Barrier` calls `vkCmdPipelineBarrier2` inside dynamic rendering without the required features and dependency restrictions. Reports `09553`, `07891`, and `09586`. |
| `TestMultipleRenderTargets` | Different per-attachment blend states require the device feature `independentBlend`. The backend does not enable it. Reports `00605`. |
| `TestTextureSubresources/cube-array` | Cube-array image views require the device feature `imageCubeArray`. The backend does not enable it. Reports `01004`. |
| `TestTextureCreatedDuringRecording` | A transfer-only image cannot have the image view that `CreateTexture` always creates. Reports `04441`. |

Resolve these findings in the backends. Do not remove these valid RHI scenarios to silence the native validation errors.

## Remaining boundaries

This is a headless suite, not complete coverage of every driver feature.

- Native surface creation, swapchain formats, acquire/present, resize, and present-mode changes need display integration tests.
  `ui/window` has a Linux surface/swapchain creation test, but that is not a complete presentation test.
- ASTC formats, the remaining integer/packed formats, stencil operations, anisotropic quality, and line/point rasterization need more fixtures.
- Existing 3D tests cover W coordinates, but do not check every W address mode. Cube tests copy faces; they do not sample directions.
- The maximum-length data test reads the portable first 128 bytes. It does not verify shader access beyond that range.
- Concurrent backend access, overlapping buffer copies, use after destruction, and destruction of in-flight resources are not supported contracts.
  Tests must not freeze accidental behavior for these cases.
- Timestamp tests check availability and order, not absolute time or minimum elapsed work.

## Shader fixtures

Each shader has one GLSL source, such as `triangle.vert.glsl`.
The generator produces `triangle.vert.spv` and `triangle.vert.metalbin` from that source.
The `.metalbin` file is a compiled Metal library, not MSL text. The shared include remains `common.glsl`.
There are no separate Metal source variants or backend-specific shader conditionals.

Regenerate all fixtures on macOS with the Vulkan SDK tools and Apple's Metal toolchain installed:

```sh
go generate ./gpu
# Equivalent, from the repository root:
make -C gpu/testdata
```

The generator uses `glslangValidator`, `spirv-val`, `spirv-cross`, and `xcrun metal` from PATH.
It compiles GLSL to Vulkan 1.3 SPIR-V, validates it, translates it to MSL, and compiles a Metal library.
Metal compilation targets Metal 3.0 and macOS 26, which the Metal 4 backend requires.
MSL exists only in a temporary directory. No manual source adjustment is required.

The generator maps descriptor decorations to the Metal RHI's texture and sampler tables without changing shader instructions.
It binds per-call data at Metal buffer 0, textures at buffer 1, and samplers at buffer 2.
It also reverses the vertex Y coordinate for Metal's framebuffer convention.
The Vulkan artifact retains the original descriptor decorations and coordinate convention.

The generator updates the artifacts only after every shader compiles successfully.
Normal test runs use the checked-in artifacts and do not need shader compilers.
`TestMetalFixturesAreCompiledLibraries` checks the Metal library headers.
`TestShaderFixturesUseOneGLSLSource` checks source/artifact pairs and rejects separate shader variants.
