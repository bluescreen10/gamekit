// Package gpu is the rendering hardware interface of GameKit. It is a thin,
// bindless and GPU-driven layer over a modern explicit API. It follows the "no
// graphics API" proposal of Sebastian Aaltonen, and maps directly onto Vulkan
// 1.3. The features that it uses are core in Vulkan 1.3: buffer_device_address,
// descriptor_indexing, dynamic_rendering and synchronization2. So it needs no
// extensions for them on 1.4. The backends are Vulkan (through KosmicKrisp on
// macOS) and native Metal 4.
//
// The design is minimal on purpose:
//
//   - Memory is a flat allocator (Alloc). Its buffers have a 64-bit device
//     address (BDA). A host buffer also has a pointer that stays mapped.
//     Shaders read and write data through raw pointers, not descriptor sets.
//   - Textures live in one global bindless heap. A Texture is a 32-bit index
//     that a shader samples with. There are no texture bindings for each draw.
//   - All the data of a draw or a dispatch goes through one 64-bit "root"
//     pointer. It is a push constant with the address of a struct in mapped
//     memory.
//   - There are no render passes (dynamic rendering), no input layouts and no
//     vertex buffers (shaders load geometry from buffers), and no layout
//     transitions. Barriers order a queue by stages, with no resource lists.
package gpu

import "unsafe"

// ----------------------------------------------------------------------------
// Resources
// ----------------------------------------------------------------------------

// Resource interfaces hide native handles. Nil means no resource; check for nil
// before calling a method. Use each resource only with its creating backend.
// After destruction, only IsValid and repeated destruction calls are permitted.
// IsValid returns false after destruction or after a fence is consumed by a wait.

// Buffer is a GPU allocation. Pass it only to its creating backend.
// A nil Buffer represents no allocation.
type Buffer interface {
	IsValid() bool
	// Addr is the device address that shaders use to access the buffer.
	Addr() uint64
	// Ptr is mapped, coherent CPU memory for MemoryHost, or nil for MemoryDevice.
	Ptr() unsafe.Pointer
	Size() uint64
	// Write copies data at byteOffset. Empty writes do nothing. Other writes panic
	// if the buffer is not mapped or the range exceeds Size.
	Write(data []byte, byteOffset uint64)
}

// Texture is a texture or view. Index is its bindless shader slot.
// A nil Texture represents no texture, including an absent resolve attachment.
type Texture interface {
	IsValid() bool
	Index() uint32
}

// Sampler selects texture sample behavior. Index is its bindless shader slot.
type Sampler interface {
	IsValid() bool
	Index() uint32
}

// Pipeline is a compute or graphics pipeline.
type Pipeline interface {
	IsValid() bool
}

// Swapchain is a presentation chain. AcquireNext returns its backbuffer.
type Swapchain interface {
	IsValid() bool
}

// Surface is a backend-specific presentation surface created from a native
// window or view.
type Surface uintptr

// IsValid reports whether the surface has a native backend handle.
func (s Surface) IsValid() bool {
	return s != 0
}

// SurfaceTarget is a native drawable that a Backend can turn into a Surface.
// UI packages implement this interface without needing to know which GPU API
// will consume the target.
type SurfaceTarget interface {
	NativeSurface() NativeSurface
}

// NativeSurface describes the platform object underlying a SurfaceTarget.
// Display is used by window systems such as X11 and is zero otherwise.
type NativeSurface struct {
	Kind    NativeSurfaceKind
	Handle  uintptr
	Display uintptr
}

// NativeSurfaceKind identifies the native window-system object in a target.
type NativeSurfaceKind uint8

const (
	NativeSurfaceUnknown NativeSurfaceKind = iota
	NativeSurfaceCocoaWindow
	NativeSurfaceCocoaView
	NativeSurfaceWin32Window
	NativeSurfaceXlibWindow
)

// SwapchainDescriptor describes a window's presentation chain.
type SwapchainDescriptor struct {
	Width, Height uint32
	// Format is the backbuffers' format, one of Backend.SwapchainFormats for the
	// surface. An sRGB format lets shaders write linear colour: the hardware encodes it
	// as it stores, and decodes it to blend. FormatUndefined picks the backend's
	// default, an 8-bit unorm format.
	Format Format
	// PresentMode is when a presented frame reaches the display; the zero value waits
	// for its refresh.
	PresentMode PresentMode
}

// PresentMode is when a presented frame reaches the display.
type PresentMode uint8

const (
	// PresentVSync shows each frame at the display's next refresh, never tearing. A
	// frame that finishes early waits, which also paces rendering to the refresh rate.
	PresentVSync PresentMode = iota
	// PresentImmediate shows each frame when it is presented, without a wait
	// for a refresh. Frames run as fast as the GPU can draw them, and can tear.
	// Where the display cannot show a frame during a refresh, the backend uses
	// PresentMailbox. Where that is not available, it uses PresentVSync.
	PresentImmediate
	// PresentMailbox shows, at each refresh, the newest frame that is complete.
	// It never tears. Frames run as fast as the GPU can draw them, and a frame
	// that a newer one replaces before a refresh never shows. A backend without
	// this mode uses PresentVSync. Metal has no such mode.
	PresentMailbox
)

// Fence is a submission completion token. A nil Fence needs no wait.
type Fence interface {
	IsValid() bool
}

// QueryPool is a set of GPU timestamp queries (for profiling pass/frame time).
// CreateTimestampPool returns nil when timestamps are unavailable.
type QueryPool interface {
	IsValid() bool
}

// ----------------------------------------------------------------------------
// Enums
// ----------------------------------------------------------------------------

// MemoryType selects where an allocation lives and whether it is CPU-mapped.
type MemoryType uint8

const (
	// MemoryHost is CPU-visible, coherent, persistently mapped (ReBAR-style):
	// the buffer exposes both Addr and Ptr. Ideal for per-frame upload data.
	MemoryHost MemoryType = iota
	// MemoryDevice is GPU-only: Addr but no Ptr. Populate via CopyBuffer.
	MemoryDevice
)

// Format is a format of texels and attachments. This is the full list of
// formats that the RHI knows on all its platforms. No single Backend supports
// all of them. Call Backend.SupportedFormats to find the formats of a backend.
type Format uint16

const (
	FormatUndefined Format = iota

	// 8-bit per channel, unsigned normalized.
	FormatR8Unorm
	FormatRG8Unorm
	FormatRGBA8Unorm
	FormatBGRA8Unorm
	FormatRGBA8Srgb
	FormatBGRA8Srgb

	// 8-bit per channel, signed normalized.
	FormatR8Snorm
	FormatRG8Snorm
	FormatRGBA8Snorm

	// 8-bit per channel, integer.
	FormatR8Uint
	FormatRG8Uint
	FormatRGBA8Uint
	FormatR8Sint
	FormatRG8Sint
	FormatRGBA8Sint

	// 16-bit per channel, unsigned/signed normalized.
	FormatR16Unorm
	FormatRG16Unorm
	FormatRGBA16Unorm
	FormatR16Snorm
	FormatRG16Snorm
	FormatRGBA16Snorm

	// 16-bit per channel, integer.
	FormatR16Uint
	FormatRG16Uint
	FormatRGBA16Uint
	FormatR16Sint
	FormatRG16Sint
	FormatRGBA16Sint

	// 16-bit per channel, float.
	FormatR16F
	FormatRG16F
	FormatRGBA16F

	// 32-bit per channel, integer.
	FormatR32Uint
	FormatRG32Uint
	FormatRGBA32Uint
	FormatR32Sint
	FormatRG32Sint
	FormatRGBA32Sint

	// 32-bit per channel, float.
	FormatR32F
	FormatRG32F
	FormatRGBA32F

	// Packed.
	FormatRGB10A2Unorm
	FormatRGB10A2Uint
	FormatRG11B10F
	FormatRGB9E5F

	// Depth / stencil.
	FormatDepth16Unorm
	FormatDepth32F
	FormatDepth24Stencil8
	FormatDepth32FStencil8
	FormatStencil8

	// Desktop block compression (BC / DirectX Texture Compression).
	FormatBC1Unorm
	FormatBC1Srgb
	FormatBC3Unorm
	FormatBC3Srgb
	FormatBC4Unorm
	FormatBC4Snorm
	FormatBC5Unorm
	FormatBC5Snorm
	FormatBC6HFloat
	FormatBC6HUFloat
	FormatBC7Unorm
	FormatBC7Srgb

	// Mobile block compression: ETC2/EAC.
	FormatETC2RGB8Unorm
	FormatETC2RGB8Srgb
	FormatETC2RGBA8Unorm
	FormatETC2RGBA8Srgb
	FormatEACR11Unorm
	FormatEACRG11Unorm

	// Mobile block compression: ASTC LDR.
	FormatASTC4x4Unorm
	FormatASTC4x4Srgb
	FormatASTC5x5Unorm
	FormatASTC5x5Srgb
	FormatASTC6x6Unorm
	FormatASTC6x6Srgb
	FormatASTC8x8Unorm
	FormatASTC8x8Srgb
	FormatASTC10x10Unorm
	FormatASTC10x10Srgb
	FormatASTC12x12Unorm
	FormatASTC12x12Srgb
)

// IsDepth reports whether f carries a depth aspect.
func (f Format) IsDepth() bool {
	switch f {
	case FormatDepth16Unorm, FormatDepth32F, FormatDepth24Stencil8, FormatDepth32FStencil8:
		return true
	default:
		return false
	}
}

// IsStencil reports whether f carries a stencil aspect.
func (f Format) IsStencil() bool {
	switch f {
	case FormatDepth24Stencil8, FormatDepth32FStencil8, FormatStencil8:
		return true
	default:
		return false
	}
}

// TextureUsage is a bitmask of intended uses.
type TextureUsage uint16

const (
	TextureSampled      TextureUsage = 1 << iota // sampled in shaders (bindless heap)
	TextureStorage                               // read/write storage image
	TextureRenderTarget                          // color attachment
	TextureDepth                                 // depth/stencil attachment
	TextureTransfer                              // copy src/dst
	// TextureTransient marks an attachment that lives only within a render
	// pass. Each pass that uses it clears it or ignores its contents (LoadClear
	// or LoadDontCare). The pass keeps nothing of it (StoreDontCare), but a
	// multisampled one can resolve as the pass ends. It cannot be sampled,
	// written by shaders or copied. No Barrier can split a pass that it is
	// bound to. In return, a tile-based GPU never gives it memory. Metal makes
	// it memoryless on Apple GPUs. Vulkan gives it lazily allocated memory
	// where the device has some. Elsewhere it is an ordinary attachment with
	// the same rules.
	TextureTransient
)

// TextureKind selects the view dimension.
type TextureKind uint8

const (
	Texture2D TextureKind = iota
	Texture2DArray
	TextureCube
	TextureCubeArray
	Texture3D
)

// Stage is a coarse pipeline stage for barriers (synchronization2). Combine with OR.
type Stage uint32

const (
	StageNone        Stage = 0
	StageIndirect    Stage = 1 << iota // indirect command consumption
	StageVertex                        // vertex shading + attribute/index fetch
	StageFragment                      // fragment shading
	StageColorOutput                   // color attachment writes
	StageDepth                         // depth/stencil test+write
	StageCompute                       // compute shading
	StageTransfer                      // copies/blits
	StageAll         Stage = 0xFFFFFFFF
)

// BarrierFlags carry the rare extra hazards that stage granularity can't express.
type BarrierFlags uint32

const (
	// HazardDescriptors: descriptor-heap contents written this batch must be
	// visible to subsequent shader access (Aaltonen's only hazard flag).
	HazardDescriptors BarrierFlags = 1 << iota
)

// IndexType is the width of the entries in an index buffer.
//
// 8-bit indices are not available on purpose. Vulkan supports them
// (VK_KHR_index_type_uint8), but MTLIndexType of Metal has only 16 and 32 bits.
// So an 8-bit RHI value cannot work on every backend.
type IndexType uint8

const (
	// IndexUint32 is first, so that it is the zero value. Every existing index
	// buffer uses it. So a field that the caller forgets reads them correctly,
	// and does not read 32-bit data as 16-bit.
	IndexUint32 IndexType = iota
	IndexUint16
)

// Size is the width of one index in bytes.
func (t IndexType) Size() uint32 {
	if t == IndexUint16 {
		return 2
	}
	return 4
}

// Topology is the kind of primitive that a pipeline draws.
type Topology uint8

const (
	TopologyTriangles Topology = iota
	TopologyTriangleStrip
	TopologyLines
	TopologyPoints
)

// CullMode selects face culling.
type CullMode uint8

const (
	CullNone CullMode = iota
	CullBack
	CullFront
)

// CompareOp is a depth/stencil comparison.
type CompareOp uint8

const (
	CompareNever CompareOp = iota
	CompareLess
	CompareEqual
	CompareLessEqual
	CompareGreater
	CompareNotEqual
	CompareGreaterEqual
	CompareAlways
)

// LoadOp / StoreOp control attachment load/store in dynamic rendering.
type LoadOp uint8

const (
	LoadDontCare LoadOp = iota
	LoadClear
	LoadKeep
)

// StoreOp is what a render pass does with an attachment at its end.
type StoreOp uint8

const (
	StoreDontCare StoreOp = iota
	StoreKeep
)

// ----------------------------------------------------------------------------
// Descriptors
// ----------------------------------------------------------------------------

// TextureDescriptor describes a texture to create. It is registered into the bindless
// heap when it has TextureSampled usage; Texture.Index returns the heap slot.
type TextureDescriptor struct {
	Kind          TextureKind
	Width, Height uint32
	Depth         uint32 // 3D depth; else 1
	Layers        uint32 // array layers / cube faces; else 1
	Mips          uint32 // 0 => 1
	Format        Format
	Usage         TextureUsage
	// Samples is the number of samples in each pixel (MSAA). 0 and 1 both mean
	// one. A multisampled texture is a 2D render target or depth buffer with
	// one mip. It cannot be filtered or copied. A render pass can resolve it
	// into a single-sample texture (see ColorAttachment.ResolveTexture). With
	// TextureSampled usage, a shader can also read its samples one at a time.
	// It uses texelFetch through the heap declared as texture2DMS (texture2d_ms
	// on Metal), at the same index as any other texture.
	Samples uint8
	Label   string
}

// SamplerDescriptor describes a bindless sampler.
type SamplerDescriptor struct {
	MinLinear, MagLinear, MipLinear bool
	AddressU, AddressV, AddressW    AddressMode
	Compare                         CompareOp // non-CompareNever => comparison sampler (shadows)
	MaxAnisotropy                   uint8
	Label                           string
}

// AddressMode is what a sampler reads for coordinates outside 0 to 1.
type AddressMode uint8

const (
	AddressClamp AddressMode = iota
	AddressRepeat
	AddressMirror
)

// BlendState is optional per-target blending (kept minimal, separate from PSO
// permutations per the design).
type BlendState struct {
	Enable                      bool
	SrcColor, DstColor, ColorOp BlendFactorOp
	SrcAlpha, DstAlpha, AlphaOp BlendFactorOp
	WriteMask                   uint8 // bit0..3 = RGBA; 0 => all
}

// BlendFactorOp is the blend of one part of a color: the color or the alpha. Op
// combines the source times Src with the destination times Dst.
type BlendFactorOp struct {
	Src, Dst BlendFactor
	Op       BlendOp
}

// BlendFactor is the factor that a blend multiplies a color by.
type BlendFactor uint8

const (
	BlendZero BlendFactor = iota
	BlendOne
	BlendSrcAlpha
	BlendOneMinusSrcAlpha
	BlendDstAlpha
	BlendOneMinusDstAlpha
)

// BlendOp is the operation that combines the source and the destination of
// a blend.
type BlendOp uint8

const (
	BlendAdd BlendOp = iota
	BlendSubtract
	BlendReverseSubtract
	BlendMin
	BlendMax
)

// PipelineDescriptor is the minimal graphics pipeline description: shaders + the
// formats/topology that actually affect codegen. Viewport, scissor, blend
// constants and stencil ref are dynamic; per-draw data comes via the root pointer.
// Shader bytes are backend-specific: Vulkan accepts SPIR-V; Metal accepts MSL,
// metallib, or a precompiled artifact containing local threadgroup metadata.
type PipelineDescriptor struct {
	VertexShader []byte
	// FragmentShader can be nil, for a pipeline that writes only depth, such as
	// a shadow map or a depth prepass. That is not the same as a shader that
	// outputs nothing. Such a fragment stage still runs for each fragment. With
	// a pass that has a colour attachment, it writes an UNDEFINED value and
	// does not keep the old value.
	FragmentShader []byte
	VertexEntry    string // empty => backend default (Vulkan: "main", Metal: "main0")
	FragmentEntry  string // empty => backend default (Vulkan: "main", Metal: "main0")

	Topology     Topology
	ColorFormats []Format // dynamic-rendering color attachment formats
	DepthFormat  Format   // FormatUndefined => no depth
	// Samples must match the sample count of the attachments the pipeline draws into;
	// 0 and 1 both mean one.
	Samples uint8

	CullMode     CullMode
	FrontFaceCW  bool // front face is clockwise (vs the default counter-clockwise)
	DepthTest    bool
	DepthWrite   bool
	DepthCompare CompareOp
	Blend        []BlendState // per color target; nil => opaque

	// Constants sets the shaders' specialization constants, as for a compute pipeline.
	// It specializes both stages: a stage ignores any constant it does not declare.
	Constants map[string]float64

	Label string
}

// ComputePipelineDescriptor describes a compute pipeline.
type ComputePipelineDescriptor struct {
	Shader []byte
	Entry  string // empty => backend default (Vulkan: "main", Metal: "main0")
	// WorkgroupSize is the number of invocations in one workgroup, in x, y and z: the
	// local_size the shader declares (`layout(local_size_x = 64) in;` in GLSL). Every
	// dimension must be at least 1. Dispatch counts workgroups, not invocations.
	//
	// The pipeline must state it because Metal does not keep it in a compiled kernel:
	// Metal takes the size with each dispatch. Vulkan reads it from the shader, and
	// creating the pipeline panics if the two sizes are different.
	WorkgroupSize [3]uint32
	// Constants sets the specialization constants of the shader when the
	// pipeline is created. These are `layout(constant_id = N) const` in GLSL
	// and `[[function_constant(N)]]` in Metal, much like the pipeline constants
	// of WebGPU. The value is fixed for the life of the pipeline. So the
	// compiler folds it and removes the branches that it excludes. One shader
	// source serves several pipelines, and each one pays only for the work that
	// it keeps. A constant that is not in the map keeps the default that its
	// shader declares. Unlike WebGPU, the pipeline ignores a constant that the
	// shader does not declare. So one set of constants can serve every pipeline
	// of a pass, whether each shader uses them or not.
	//
	// A key is the name of the constant in the shader, or its ID in decimal
	// ("3"). A name needs a shader compiled with its debug names, which an
	// optimizing compile (glslc -O) removes. An ID always works. A value is
	// converted to the declared type of the constant. A bool is whether the
	// value is not zero. An int or uint must be a whole number in the range of
	// the type. A float is rounded to 32 bits. Creating the pipeline panics for
	// a value that the type of its constant cannot hold.
	Constants map[string]float64
	Label     string
}

// RenderTargets is the dynamic-rendering attachment set for BeginRenderPass.
type RenderTargets struct {
	Color []ColorAttachment
	Depth *DepthAttachment
}

// ColorAttachment is a color target of a render pass.
type ColorAttachment struct {
	Texture Texture
	Load    LoadOp
	Store   StoreOp
	Clear   [4]float32
	// ResolveTexture, when valid, receives the average of the samples of each
	// pixel at the end of the pass. Then Texture must be multisampled, and
	// ResolveTexture must be a single-sample texture of the same size and
	// format. Store must be StoreDontCare, because the resolve is the last use
	// of the samples. Metal does not reliably resolve samples that it also
	// stores. With a second attachment in the pass, an M-series GPU did not
	// write the resolve texture in 39 of 40 frames. So no backend accepts it.
	ResolveTexture Texture
}

// DepthAttachment is the depth target of a render pass.
type DepthAttachment struct {
	Texture Texture
	Load    LoadOp
	Store   StoreOp
	Clear   float32
	// ResolveTexture, when valid, receives one depth per pixel at the end of the pass:
	// sample zero's, the one resolve every device supports. As for a colour attachment,
	// Texture must then be multisampled, ResolveTexture a single-sample texture of the
	// same size and format, and Store StoreDontCare.
	ResolveTexture Texture
	// ReadOnly binds the depth buffer for testing only (no writes), so the same image
	// may be sampled from the bindless heap during the pass. A pipeline used with it
	// must have DepthWrite false.
	ReadOnly bool
}

// ----------------------------------------------------------------------------
// Backend
// ----------------------------------------------------------------------------

// Backend is a device implementation (Vulkan or Metal). All
// creation is immediate; there are no descriptor sets or pipeline layouts to
// manage — resources are reached through addresses and the bindless heap.
// Callers own resource destruction. Wait for GPU completion, then destroy each
// resource before its final Backend.Destroy call. Destroy does not release caller-owned resources.
type Backend interface {
	// Init gets the device, its queues and the bindless heap. Everything that
	// uses one Backend value shares its device. Each Init adds a user, and a
	// Destroy removes one. The device lives until the last user is gone. Only
	// the first Init does work.
	Init() error
	// SupportedFormats lists the Format values this backend can create textures
	// with (a subset of the full Format catalog above). Query it before choosing
	// a format for an asset pipeline or render target that must run on every
	// backend.
	SupportedFormats() []Format
	// Memory.
	Alloc(size uint64, mem MemoryType, label string) Buffer
	Free(Buffer)

	// Bindless resources.
	CreateTexture(TextureDescriptor) Texture
	DestroyTexture(Texture)
	// TextureView adds a view, such as a single array layer or mip, to the heap
	// and returns its index. The view is sampled. A view of exactly one mip of
	// a texture with TextureStorage usage can also be written, at the same
	// index. A compute shader writes one level of a mip chain this way.
	TextureView(t Texture, kind TextureKind, baseMip, mipCount, baseLayer, layerCount uint32) Texture
	CreateSampler(SamplerDescriptor) Sampler
	DestroySampler(Sampler)

	// Pipelines.
	CreateComputePipeline(ComputePipelineDescriptor) Pipeline
	CreateGraphicsPipeline(PipelineDescriptor) Pipeline
	DestroyPipeline(Pipeline)

	// Presentation. A Surface is created from a native SurfaceTarget, then used
	// to query formats and create a swapchain.
	CreateSurface(target SurfaceTarget) (Surface, error)
	// SwapchainFormats lists the backbuffer formats the surface can present, for
	// SwapchainDescriptor.Format.
	SwapchainFormats(surface Surface) []Format
	// CreateSwapchain fails when desc.Format is not one of SwapchainFormats.
	CreateSwapchain(surface Surface, desc SwapchainDescriptor) (Swapchain, error)
	// DestroySwapchain releases the swapchain and its backbuffers. Accepts nil.
	// Wait for GPU completion before calling it. Do not destroy backbuffers separately.
	DestroySwapchain(Swapchain)
	// ResizeSwapchain recreates the backbuffers at a new size, keeping the rest of the
	// swapchain's descriptor. Wait for all submissions that use it before this call.
	ResizeSwapchain(sc Swapchain, width, height uint32)
	// SetPresentMode changes when the swapchain's frames reach the display, keeping the
	// rest of its descriptor. Wait for all submissions that use it before this call.
	SetPresentMode(sc Swapchain, mode PresentMode)
	// AcquireNext returns the next backbuffer as a render-target Texture plus a
	// fence that signals when it's safe to reuse.
	// The swapchain owns the returned texture. Present, resize, or destruction may invalidate it.
	AcquireNext(sc Swapchain) (Texture, Fence)
	// Present ends+submits the recorded command list (synced to the acquire) and
	// presents the backbuffer. Use this instead of Submit for on-screen frames.
	Present(sc Swapchain, cmd CommandBuffer)
	SwapchainFormat(sc Swapchain) Format

	// Command recording (transient per frame).
	Begin() CommandBuffer
	Submit(cl CommandBuffer) Fence

	// Wait blocks until the submission completes, then consumes its fence.
	// Wait accepts nil and consumed fences. Wait on every fence before backend shutdown.
	Wait(Fence)

	// GPU timing. CreateTimestampPool makes a pool of count timestamp slots;
	// ReadTimestamps reads them back (call after the writes have completed, e.g.
	// after Present or Wait). Convert a tick delta to nanoseconds with
	// TimestampPeriod. Record writes with CommandBuffer.WriteTimestamp.
	CreateTimestampPool(count uint32) QueryPool
	DestroyTimestampPool(QueryPool)
	ReadTimestamps(pool QueryPool, count uint32) []uint64
	TimestampPeriod() float64 // nanoseconds per timestamp tick

	// MaxDataSize is the largest `data` that a draw or dispatch accepts, in
	// bytes.
	//
	// It changes with the driver more than with the hardware. The same Apple
	// GPU reports 4096 through MoltenVK and 256 through KosmicKrisp. So you
	// must query it, not assume it. Put data that does not fit in a buffer, and
	// pass its address in data.
	MaxDataSize() int32

	Destroy()
}

// CommandBuffer records GPU work. It is transient: acquire with Backend.Begin,
// submit once with Backend.Submit, discard. Recording order is execution order
// on the queue; use Barrier to order dependent stages.
type CommandBuffer interface {
	// Dynamic rendering (no render pass objects).
	BeginRenderPass(RenderTargets)
	EndRenderPass()

	// SetPipeline binds a pipeline; compute vs graphics is inferred from the
	// pipeline's own kind (no separate bind-point call).
	SetPipeline(Pipeline)

	// Dynamic state. Each render pass starts with a viewport and a scissor
	// that cover its whole attachments, with depths from 0 to 1, so a pass
	// that draws to every pixel needs neither call. A value set in one pass
	// does not carry over to the next.
	SetViewport(x, y, width, height, minDepth, maxDepth float32)
	SetScissor(x, y, width, height int32)

	// SetDepthBias offsets fragment depth to fight shadow acne / z-fighting
	// (e.g. shadow-map rendering): depth += bias + slope*maxSlope, clamped to
	// clamp (0 => unclamped). It is dynamic per Draw like viewport/scissor;
	// pass all zero to disable. Only meaningful when the bound pipeline has
	// DepthTest or DepthWrite enabled.
	SetDepthBias(bias, slope, clamp float32)

	// Every draw and dispatch carries its own `data`: the bytes that the shader
	// reads as push constants. Use utils.ToBytes to pass a struct.
	//
	// It is a parameter and not bound state, on purpose. With bound state that
	// stays between draws, it is easy to forget to set it. Then a draw silently
	// uses the parameters of the previous draw, and renders the wrong result. A
	// parameter for each call makes that mistake impossible.
	//
	// data must not be larger than Backend.MaxDataSize(). Put larger data in a
	// buffer, and pass its device address in data. Do the same for data that a
	// shader reads only in some conditions, because an address costs 8 bytes
	// for any size.
	//
	// The command copies the bytes when it records, so data need not live after
	// the call. nil is valid for shaders that read nothing.
	//
	// There are no vertex or index buffer bindings, because shaders load
	// geometry from buffers by address. A draw that uses an index buffer still
	// binds it, because indexing is fixed-function.
	Draw(data []byte, vertexCount, instanceCount, firstVertex, firstInstance uint32)
	DrawIndexed(data []byte, indexBuf Buffer, indexType IndexType, indexCount, instanceCount, firstIndex uint32, vertexOffset int32, firstInstance uint32)
	DrawIndexedIndirect(data []byte, indexBuf Buffer, indexType IndexType, args Buffer, argsOffset uint64, drawCount, stride uint32)

	// Dispatch runs the last set compute pipeline in x by y by z workgroups.
	// Each workgroup has the WorkgroupSize invocations of the pipeline. So a
	// dimension runs its count times its size. To cover n items with a size of
	// 64, dispatch (n+63)/64 workgroups. The last workgroup can be partly
	// outside the n items, so the shader must check gl_GlobalInvocationID
	// against n.
	Dispatch(data []byte, x, y, z uint32)
	// DispatchIndirect is Dispatch with workgroup counts that the GPU reads
	// from args at offset when it runs the command. The counts are three
	// uint32s, x, y and z, 12 bytes in total. offset must be a multiple of 4,
	// and the 12 bytes must be inside args. The counts are workgroups, not
	// invocations. So a shader that writes them must divide by the
	// WorkgroupSize of the pipeline that reads them.
	DispatchIndirect(data []byte, args Buffer, offset uint64)

	// Barrier orders producer stages before consumer stages on the queue, with
	// no resource lists. It is the only ordering, for textures and buffers
	// alike. Nothing is ordered implicitly, not even two render passes onto the
	// same target. A command that reads or writes what an earlier command wrote
	// needs a barrier between them. An example is Barrier(StageColorOutput,
	// StageFragment) before a pass samples an image that it just rendered.
	Barrier(src, dst Stage, flags BarrierFlags)

	// GPU timestamps. ResetTimestamps clears a pool's slots (record before writing,
	// outside a rendering scope); WriteTimestamp records the GPU clock into slot
	// index once execution reaches `at`.
	ResetTimestamps(pool QueryPool, count uint32)
	WriteTimestamp(pool QueryPool, index uint32, at Stage)

	// Copies.
	CopyBuffer(dst, src Buffer, dstOffset, srcOffset, size uint64)
	CopyBufferToTexture(dst Texture, mip, layer uint32, src Buffer, srcOffset uint64)
	CopyTextureToBuffer(dst Buffer, src Texture, mip, layer uint32) // readback/screenshot
	// CopyTextureToTexture copies one mip and layer of src into the same mip
	// and layer of dst. The two must have the same size and format, and neither
	// can be multisampled. Both need TextureTransfer usage. dst can be a
	// swapchain image.
	CopyTextureToTexture(dst, src Texture, mip, layer uint32)
}
