// Package test is a gpu.Backend in the process, with plain Go memory. It tests
// code that uses the gpu package without a real GPU device or driver.
//
// It is not a software renderer. Draws and dispatches do nothing, and nothing
// is rasterized or computed. It gives the memory model correctly. Alloc and
// Free give real storage, and a MemoryHost buffer has a live Ptr, as the mapped
// memory of a real device has. CopyBuffer, CopyBufferToTexture and
// CopyTextureToBuffer move real bytes between them. That covers the tests of
// the life of buffers and textures, of the records of resources, and of
// uploads. A test that needs rendered pixels needs a real backend.
//
// It registers itself as "test" and does not make itself the default. So an
// import of this package does not replace the backend that gpu/default selects.
// A caller that wants it asks for it by name: gpu.New(&gpu.Config{Backend:
// test.BackendName}).
package test

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/bluescreen10/gamekit/gpu"
)

// Backend implements gpu.Backend (asserted here so signature drift is a compile
// error, not a late failure at the first cross-package use).
var _ gpu.Backend = (*Backend)(nil)

// buffer is the storage of one buffer that Alloc made. The backend keeps it for
// every MemoryType. So CopyBuffer, CopyBufferToTexture and CopyTextureToBuffer
// can move real bytes into or out of a MemoryDevice buffer, which has no Ptr.
type buffer struct {
	reference
	data   []byte
	mapped bool
}

// texture is the storage of one texture that CreateTexture made: the bytes of
// every mip level, one after the other. offset[m] is the byte offset where mip
// m starts, and offset[mips] is the total size. Array layers and cube faces are
// part of the byte range of each mip, and have no separate address. This
// backend only moves bytes and does not need to know their layer.
type texture struct {
	reference
	index  uint32
	format gpu.Format
	data   []byte
	offset []uint64
}

// Backend is the in-memory gpu.Backend. Its zero value is usable.
type Backend struct {
	mu sync.Mutex

	nextTexIndex     uint32
	nextSamplerIndex uint32
	nextTick         uint64
}

// New creates an unconnected Backend. Init is a no-op — there is no device to open —
// but callers should still call it, since gpu.Backend requires it.
func New() *Backend {
	return &Backend{}
}

// Init does nothing: the backend has no device.
func (b *Backend) Init() error {
	return nil
}

// ----------------------------------------------------------------------------
// Memory
// ----------------------------------------------------------------------------

// Alloc creates a buffer of size bytes in Go memory. A MemoryHost buffer has
// a pointer in Buffer.Ptr, as mapped device memory has.
func (b *Backend) Alloc(size uint64, mem gpu.MemoryType, label string) gpu.Buffer {
	b.mu.Lock()
	defer b.mu.Unlock()

	buf := &buffer{data: make([]byte, size), mapped: mem == gpu.MemoryHost}
	buf.reference = reference{backend: b}
	return buf
}

// Free destroys the buffer.
func (b *Backend) Free(buf gpu.Buffer) {
	b.mu.Lock()
	defer b.mu.Unlock()
	destroyResource[*buffer](b, buf)
}

// ----------------------------------------------------------------------------
// Bindless resources
// ----------------------------------------------------------------------------

// CreateTexture creates a texture with its texels in Go memory, so that the
// copy commands move real bytes.
func (b *Backend) CreateTexture(desc gpu.TextureDescriptor) gpu.Texture {
	b.mu.Lock()
	defer b.mu.Unlock()

	texelSize, ok := texelSizes[desc.Format]
	if !ok {
		panic(fmt.Sprintf("gpu/test: CreateTexture: unsupported format %v (block-compressed "+
			"formats aren't supported — this backend only stores raw texel bytes)", desc.Format))
	}

	mips := max(desc.Mips, 1)
	depth := max(desc.Depth, 1)
	layers := max(desc.Layers, 1)

	offset := make([]uint64, mips+1)
	width, height := desc.Width, desc.Height
	for m := range mips {
		levelSize := uint64(max(width, 1)) * uint64(max(height, 1)) * uint64(depth) * uint64(layers) * uint64(texelSize)
		offset[m+1] = offset[m] + levelSize
		width, height = width/2, height/2
	}

	tex := &texture{
		format: desc.Format,
		data:   make([]byte, offset[mips]),
		offset: offset,
	}

	var index uint32
	if desc.Usage&gpu.TextureSampled != 0 {
		b.nextTexIndex++
		index = b.nextTexIndex
	}
	tex.index = index
	tex.reference = reference{backend: b}
	return tex
}

// DestroyTexture destroys the texture.
func (b *Backend) DestroyTexture(t gpu.Texture) {
	b.mu.Lock()
	defer b.mu.Unlock()
	destroyResource[*texture](b, t)
}

// TextureView gives another bindless index for the same storage. This backend
// has no real views of parts of a texture, only bytes. So a view is the same as
// its texture.
func (b *Backend) TextureView(t gpu.Texture, kind gpu.TextureKind, baseMip, mipCount, baseLayer, layerCount uint32) gpu.Texture {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextTexIndex++
	view := *resourceOf[*texture](b, t)
	view.reference = reference{}
	view.index = b.nextTexIndex
	view.reference = reference{backend: b}
	return &view
}

// CreateSampler creates a sampler with the next bindless index.
func (b *Backend) CreateSampler(desc gpu.SamplerDescriptor) gpu.Sampler {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextSamplerIndex++
	s := &sampler{index: b.nextSamplerIndex}
	s.reference = reference{backend: b}
	return s
}

// DestroySampler destroys the sampler.
func (b *Backend) DestroySampler(s gpu.Sampler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	destroyResource[*sampler](b, s)
}

// ----------------------------------------------------------------------------
// Pipelines
// ----------------------------------------------------------------------------

// CreateComputePipeline creates a pipeline that runs nothing. It panics for a
// workgroup size with a zero dimension, as a real backend does.
func (b *Backend) CreateComputePipeline(d gpu.ComputePipelineDescriptor) gpu.Pipeline {
	if size := d.WorkgroupSize; size[0] == 0 || size[1] == 0 || size[2] == 0 {
		panic(fmt.Sprintf("gpu/test: CreateComputePipeline(%q): every WorkgroupSize dimension must be at least 1, not %v", d.Label, size))
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	p := &pipeline{}
	p.reference = reference{backend: b}
	return p
}

// CreateGraphicsPipeline creates a pipeline that draws nothing.
func (b *Backend) CreateGraphicsPipeline(gpu.PipelineDescriptor) gpu.Pipeline {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := &pipeline{}
	p.reference = reference{backend: b}
	return p
}

// DestroyPipeline destroys the pipeline.
func (b *Backend) DestroyPipeline(p gpu.Pipeline) {
	b.mu.Lock()
	defer b.mu.Unlock()
	destroyResource[*pipeline](b, p)
}

// ----------------------------------------------------------------------------
// Presentation
// ----------------------------------------------------------------------------

// swapchainState is a fake swapchain's single backbuffer — there is no compositor to
// present to, so there is nothing to cycle between multiple images for.
type swapchainState struct {
	reference
	width, height uint32
	format        gpu.Format
	presentMode   gpu.PresentMode
	backbuffer    *texture
}

func (b *Backend) createBackbufferLocked(width, height uint32, format gpu.Format) *texture {
	texelSize := texelSizes[format]
	size := uint64(width) * uint64(height) * uint64(texelSize)
	t := &texture{
		format: format,
		data:   make([]byte, size),
		offset: []uint64{0, size},
	}
	t.reference = reference{backend: b}
	return t
}

// surfaceFormats is what this backend's pretend surfaces present.
var surfaceFormats = []gpu.Format{gpu.FormatBGRA8Unorm, gpu.FormatBGRA8Srgb}

// CreateSurface returns a surface for any target that is not nil.
func (b *Backend) CreateSurface(target gpu.SurfaceTarget) (gpu.Surface, error) {
	if target == nil {
		return 0, errors.New("gpu/test: nil surface target")
	}
	return 1, nil
}

// SwapchainFormats returns the formats that a swapchain of the backend can
// have.
func (b *Backend) SwapchainFormats(surface gpu.Surface) []gpu.Format {
	return slices.Clone(surfaceFormats)
}

// CreateSwapchain creates a swapchain with one backbuffer in Go memory.
func (b *Backend) CreateSwapchain(surface gpu.Surface, desc gpu.SwapchainDescriptor) (gpu.Swapchain, error) {
	format := desc.Format
	if format == gpu.FormatUndefined {
		format = gpu.FormatBGRA8Unorm
	}
	if !slices.Contains(surfaceFormats, format) {
		return nil, fmt.Errorf("gpu/test: swapchain format %v is not one the surface presents", format)
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	s := &swapchainState{
		width:       desc.Width,
		height:      desc.Height,
		format:      format,
		presentMode: desc.PresentMode,
		backbuffer:  b.createBackbufferLocked(desc.Width, desc.Height, format),
	}
	s.reference = reference{backend: b}
	return s, nil
}

// ResizeSwapchain replaces the backbuffer with one of a new size.
func (b *Backend) ResizeSwapchain(sc gpu.Swapchain, width, height uint32) {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := resourceOf[*swapchainState](b, sc)
	if st == nil || !st.IsValid() {
		return
	}
	st.backbuffer.reference.destroy()
	st.width, st.height = width, height
	st.backbuffer = b.createBackbufferLocked(width, height, st.format)
}

// DestroySwapchain destroys the swapchain and its backbuffer.
func (b *Backend) DestroySwapchain(sc gpu.Swapchain) {
	b.mu.Lock()
	defer b.mu.Unlock()

	s := resourceOf[*swapchainState](b, sc)
	if s == nil || !s.IsValid() {
		return
	}

	s.backbuffer.reference.destroy()
	s.reference.destroy()
}

// SetPresentMode records mode; there is no display for it to change anything on.
func (b *Backend) SetPresentMode(sc gpu.Swapchain, mode gpu.PresentMode) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if st := resourceOf[*swapchainState](b, sc); st != nil && st.IsValid() {
		st.presentMode = mode
	}
}

// PresentMode is the mode the swapchain presents in, as created or last set.
func (b *Backend) PresentMode(sc gpu.Swapchain) gpu.PresentMode {
	b.mu.Lock()
	defer b.mu.Unlock()
	return resourceOf[*swapchainState](b, sc).presentMode
}

// AcquireNext returns the backbuffer and a fence that signals at once. It
// panics for an unknown swapchain.
func (b *Backend) AcquireNext(sc gpu.Swapchain) (gpu.Texture, gpu.Fence) {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := resourceOf[*swapchainState](b, sc)
	if st == nil || !st.IsValid() {
		panic("gpu/test: AcquireNext on an unknown swapchain")
	}
	return st.backbuffer, &fence{reference{backend: b}}
}

// Present does nothing: the backend shows no picture.
func (b *Backend) Present(sc gpu.Swapchain, cmd gpu.CommandBuffer) {
}

// SwapchainFormat returns the format of the swapchain. It panics for an
// unknown swapchain.
func (b *Backend) SwapchainFormat(sc gpu.Swapchain) gpu.Format {
	b.mu.Lock()
	defer b.mu.Unlock()
	st := resourceOf[*swapchainState](b, sc)
	if st == nil || !st.IsValid() {
		panic("gpu/test: SwapchainFormat on an unknown swapchain")
	}
	return st.format
}

// ----------------------------------------------------------------------------
// Command recording
// ----------------------------------------------------------------------------

// Begin returns a command buffer that applies its copies as it records them.
// There is no real queue to defer work onto, so Submit and Wait have nothing to
// do.
func (b *Backend) Begin() gpu.CommandBuffer {
	return &commandBuffer{backend: b}
}

// Submit returns a fence that signals at once: the backend runs no commands.
func (b *Backend) Submit(cl gpu.CommandBuffer) gpu.Fence {
	b.mu.Lock()
	defer b.mu.Unlock()
	return &fence{reference{backend: b}}
}

// Wait retires the token. Commands already ran synchronously when recorded.
func (b *Backend) Wait(f gpu.Fence) {
	b.mu.Lock()
	defer b.mu.Unlock()

	resourceOf[*fence](b, f).wait()
}

// ----------------------------------------------------------------------------
// GPU timing
// ----------------------------------------------------------------------------

// CreateTimestampPool creates a pool of count timestamps, which stay 0, or
// returns nil for a count of 0.
func (b *Backend) CreateTimestampPool(count uint32) gpu.QueryPool {
	if count == 0 {
		return nil
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	p := &queryPool{slots: make([]uint64, count)}
	p.reference = reference{backend: b}
	return p
}

// DestroyTimestampPool destroys the timestamp pool.
func (b *Backend) DestroyTimestampPool(p gpu.QueryPool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	destroyResource[*queryPool](b, p)
}

// ReadTimestamps returns count timestamps of the pool, which are 0.
func (b *Backend) ReadTimestamps(pool gpu.QueryPool, count uint32) []uint64 {
	if pool == nil || count == 0 {
		return nil
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	p := resourceOf[*queryPool](b, pool)
	if !p.IsValid() {
		return nil
	}
	out := make([]uint64, count)
	copy(out, p.slots)
	return out
}

// TimestampPeriod is 1 nanosecond per tick: WriteTimestamp's fake clock already counts
// in whatever unit makes elapsed-time math trivial to check in a test.
func (b *Backend) TimestampPeriod() float64 {
	return 1
}

// MaxDataSize returns a generous limit: nothing in this backend actually reads
// draw/dispatch data, so there is no real ceiling to report.
func (b *Backend) MaxDataSize() int32 {
	return 1 << 16
}

// Destroy does nothing: the backend has no device.
func (b *Backend) Destroy() {
}
