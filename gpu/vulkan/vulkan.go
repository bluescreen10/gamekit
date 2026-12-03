//go:build cgo && (!darwin || gamekit_vulkan)

package vulkan

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/bluescreen10/gamekit/gpu"
	"github.com/bluescreen10/gamekit/strings"
)

// Backend implements gpu.Backend (asserted here so signature drift is a compile
// error, not a late failure at the first cross-package use).
var _ gpu.Backend = (*Backend)(nil)

// Backend is the Vulkan implementation of gpu.Backend. Only device init is wired
// so far; memory/bindless/pipelines/swapchain/commands land in sibling files.
type Backend struct {
	// users is how many Inits have no Destroy yet: the device lives while any do.
	users int

	instance vkInstance
	// maxAnisotropy is the maxSamplerAnisotropy limit of the device, which Init
	// caches. CreateSampler clamps to it. Callers ask for the quality that they
	// want, and get what the hardware can do.
	maxAnisotropy float32
	// maxDataSize is the device's push-constant limit, reported by MaxDataSize
	// and used to size the shared pipeline layout's push range.
	maxDataSize    int32
	physicalDevice vkPhysicalDevice
	// properties, memoryProperties and queueFamilies describe physicalDevice, read once
	// at Init.
	properties       vkPhysicalDeviceProperties
	memoryProperties vkPhysicalDeviceMemoryProperties
	queueFamilies    []vkQueueFamilyProperties
	device           vkDevice
	queue            vkQueue
	queueFamily      uint32

	// Bindless heap: one descriptor set (sampled/storage images + samplers) and
	// the pipeline layout every pipeline shares (that set + push-constant root).
	setLayout      vkDescriptorSetLayout
	descPool       vkDescriptorPool
	descSet        vkDescriptorSet
	pipelineLayout vkPipelineLayout

	capSampled, capStorage, capSampler uint32
	// textureNext is the next index in the sampled and storage arrays, which share one
	// index space; samplerNext the next in the sampler array.
	textureNext, samplerNext uint32

	// Transient command recording.
	cmdPool vkCommandPool

	// uninitialized holds the textures that are still in
	// VK_IMAGE_LAYOUT_UNDEFINED: new textures, and a backbuffer just acquired.
	// The next command buffer that records a pass, a dispatch, a copy or a
	// barrier first moves them to GENERAL. At the latest, the next command
	// buffer that begins moves them. This covers a texture whose first use is a
	// compute shader that writes it.
	uninitialized []*texture

	instanceExts []string

	// scratch is pinned by pin from Init to Destroy (see scratch).
	scratch *scratch
	pin     runtime.Pinner
}

// New creates the Vulkan instance/device on the first suitable (preferably
// discrete) GPU, enabling the bindless + dynamic-rendering feature set.
// instanceExtensions are extra instance extensions to enable (e.g. the surface
// extensions a windowing lib requires); pass none for headless use.
// New constructs a lazy Vulkan backend: no device is created until Init(). The
// instance extensions (e.g. surface extensions) are stored for Init to enable.
func New(instanceExtensions ...string) *Backend {
	return &Backend{
		instanceExts: instanceExtensions,
	}
}

// Init creates the Vulkan instance, device, bindless heap and command pool. Safe to
// call once; a second call is a no-op.
func (b *Backend) Init() error {
	if b.device != nil {
		b.users++
		return nil
	}
	if r := b.createInstance(); r != vkSuccess {
		return fmt.Errorf("gpu/vulkan: create instance failed (%d)", int(r))
	}
	if r := b.pickPhysical(); r != vkSuccess {
		vkDestroyInstance(b.instance, nil)
		if r == vkErrorFeatureNotPresent {
			return fmt.Errorf("gpu/vulkan: no device supports VK_KHR_unified_image_layouts")
		}
		return fmt.Errorf("gpu/vulkan: no physical device (%d)", int(r))
	}
	var properties vkPhysicalDeviceProperties
	vkGetPhysicalDeviceProperties(b.physicalDevice, &properties)
	var memoryProperties vkPhysicalDeviceMemoryProperties
	vkGetPhysicalDeviceMemoryProperties(b.physicalDevice, &memoryProperties)
	b.properties, b.memoryProperties = properties, memoryProperties
	b.queueFamilies = queueFamilies(b.physicalDevice)
	b.queueFamily = b.graphicsQueueFamily()
	if b.queueFamily == noQueueFamily {
		vkDestroyInstance(b.instance, nil)
		return fmt.Errorf("gpu/vulkan: no graphics+compute queue family")
	}
	if r := b.createDevice(); r != vkSuccess {
		vkDestroyInstance(b.instance, nil)
		return fmt.Errorf("gpu/vulkan: create device failed (%d)", int(r))
	}
	b.maxAnisotropy = float32(b.properties.limits.maxSamplerAnisotropy)
	b.maxDataSize = int32(b.properties.limits.maxPushConstantsSize)
	if err := b.initBindless(); err != nil {
		vkDestroyDevice(b.device, nil)
		vkDestroyInstance(b.instance, nil)
		return err
	}
	if err := b.initCommands(); err != nil {
		b.destroyBindless()
		vkDestroyDevice(b.device, nil)
		vkDestroyInstance(b.instance, nil)
		return err
	}
	b.scratch = new(scratch)
	b.pin.Pin(b.scratch)
	b.users = 1
	return nil
}

// createInstance targets Vulkan 1.3. It enables the optional instance
// extensions, such as the surface extensions of the windowing library, when
// there are any.
//
// TODO: make the application name configurable
//
// TODO: make allocator configurable
//
// TODO: Add VK_LAYER_KHRONOS_validation and VK_EXT_debug_utils, only enabled in
// debug mode (configurable in the Renderer)
func (b *Backend) createInstance() vkResult {
	var pin runtime.Pinner
	defer pin.Unpin()
	name := pinnedCString(&pin, "gamekit")
	ci := vkInstanceCreateInfo{
		sType: vkStructureTypeInstanceCreateInfo,
		pApplicationInfo: pinned(&pin, &vkApplicationInfo{
			sType:            vkStructureTypeApplicationInfo,
			pApplicationName: name,
			pEngineName:      name,
			apiVersion:       vkAPIVersion1_3,
		}),
		enabledExtensionCount:   cUint32(len(b.instanceExts)),
		ppEnabledExtensionNames: cStrings(&pin, b.instanceExts),
	}
	var instance vkInstance
	r := vkCreateInstance(&ci, nil, &instance)
	b.instance = instance
	return r
}

// supportsUnifiedImageLayouts reports whether pd offers
// VK_KHR_unified_image_layouts with its unifiedImageLayouts feature. Then every
// image lives in VK_IMAGE_LAYOUT_GENERAL for its whole life. This lets the gpu
// API have no layouts.
func supportsUnifiedImageLayouts(pd vkPhysicalDevice) bool {
	var n cUint32
	vkEnumerateDeviceExtensionProperties(pd, nil, &n, nil)
	if n == 0 {
		return false
	}
	exts := make([]vkExtensionProperties, n)
	vkEnumerateDeviceExtensionProperties(pd, nil, &n, &exts[0])
	found := false
	for i := range exts[:n] {
		if strings.GoString((*byte)(unsafe.Pointer(&exts[i].extensionName[0]))) == vkKhrUnifiedImageLayoutsExtensionName {
			found = true
			break
		}
	}
	if !found {
		return false
	}

	var pin runtime.Pinner
	defer pin.Unpin()
	unified := pinned(&pin, &vkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR{
		sType: vkStructureTypePhysicalDeviceUnifiedImageLayoutsFeaturesKHR,
	})
	f2 := vkPhysicalDeviceFeatures2{
		sType: vkStructureTypePhysicalDeviceFeatures2,
		pNext: unsafe.Pointer(unified),
	}
	vkGetPhysicalDeviceFeatures2(pd, &f2)
	return unified.unifiedImageLayouts == vkTrue
}

// pickPhysical chooses a device supporting unified image layouts, preferring a
// discrete GPU. VK_ERROR_FEATURE_NOT_PRESENT means devices exist but none supports them.
// TODO: allow the user to define what device they want
func (b *Backend) pickPhysical() vkResult {
	var n cUint32
	vkEnumeratePhysicalDevices(b.instance, &n, nil)
	if n == 0 {
		return vkErrorInitializationFailed
	}
	devs := make([]vkPhysicalDevice, n)
	vkEnumeratePhysicalDevices(b.instance, &n, &devs[0])

	var chosen vkPhysicalDevice
	for _, d := range devs[:n] {
		if !supportsUnifiedImageLayouts(d) {
			continue
		}
		var p vkPhysicalDeviceProperties
		vkGetPhysicalDeviceProperties(d, &p)
		discrete := p.deviceType == vkPhysicalDeviceTypeDiscreteGpu
		if chosen == nil || discrete {
			chosen = d
		}
		if discrete {
			break
		}
	}
	if chosen == nil {
		return vkErrorFeatureNotPresent
	}
	b.physicalDevice = chosen
	return vkSuccess
}

// queueFamilies returns pd's queue family properties.
// TODO: switch to vkGetPhysicalDeviceQueueFamilyProperties2
func queueFamilies(pd vkPhysicalDevice) []vkQueueFamilyProperties {
	var n cUint32
	vkGetPhysicalDeviceQueueFamilyProperties(pd, &n, nil)
	if n == 0 {
		return nil
	}
	q := make([]vkQueueFamilyProperties, n)
	vkGetPhysicalDeviceQueueFamilyProperties(pd, &n, &q[0])
	return q[:n]
}

// graphicsQueueFamily returns a family index with graphics+compute, or noQueueFamily.
func (b *Backend) graphicsQueueFamily() uint32 {
	const want = vkQueueGraphicsBit | vkQueueComputeBit
	for i, q := range b.queueFamilies {
		if q.queueFlags&want == want {
			return uint32(i)
		}
	}
	return noQueueFamily
}

// createDevice enables the 1.3 features that the gpu package uses. These are
// buffer device address, descriptor indexing (bindless heaps), dynamic
// rendering and sync2. It also enables unified image layouts, which
// pickPhysical already checked.
//
// TODO: when we move to multi-threading use dedicated transfer queues
func (b *Backend) createDevice() vkResult {
	var pin runtime.Pinner
	defer pin.Unpin()

	unified := pinned(&pin, &vkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR{
		sType:               vkStructureTypePhysicalDeviceUnifiedImageLayoutsFeaturesKHR,
		unifiedImageLayouts: vkTrue,
	})
	f13 := pinned(&pin, &vkPhysicalDeviceVulkan13Features{
		sType:            vkStructureTypePhysicalDeviceVulkan1_3Features,
		pNext:            unsafe.Pointer(unified),
		dynamicRendering: vkTrue,
		synchronization2: vkTrue,
	})
	f12 := pinned(&pin, &vkPhysicalDeviceVulkan12Features{
		sType:                                    vkStructureTypePhysicalDeviceVulkan1_2Features,
		pNext:                                    unsafe.Pointer(f13),
		bufferDeviceAddress:                      vkTrue,
		descriptorIndexing:                       vkTrue,
		runtimeDescriptorArray:                   vkTrue,
		descriptorBindingPartiallyBound:          vkTrue,
		descriptorBindingVariableDescriptorCount: vkTrue,
		descriptorBindingSampledImageUpdateAfterBind: vkTrue,
		descriptorBindingStorageImageUpdateAfterBind: vkTrue,
		descriptorBindingUpdateUnusedWhilePending:    vkTrue,
		shaderSampledImageArrayNonUniformIndexing:    vkTrue,
		shaderStorageImageArrayNonUniformIndexing:    vkTrue,
		scalarBlockLayout:                            vkTrue, // GL_EXT_scalar_block_layout in the GLSL
		timelineSemaphore:                            vkTrue,
	})
	f2 := pinned(&pin, &vkPhysicalDeviceFeatures2{
		sType: vkStructureTypePhysicalDeviceFeatures2,
		pNext: unsafe.Pointer(f12),
	})
	// Base features. drawIndirectFirstInstance lets each indirect command set
	// its own firstInstance. So one multi-draw-indirect call can cover many
	// geometries, and gl_InstanceIndex directly indexes the compacted visible
	// buffer.
	f2.features.drawIndirectFirstInstance = vkTrue
	f2.features.multiDrawIndirect = vkTrue
	// Anisotropic filtering is a base feature and must be requested explicitly,
	// or creating a sampler with anisotropyEnable is invalid.
	f2.features.samplerAnisotropy = vkTrue
	// 64-bit integers in shaders. A device address in a buffer is a
	// PhysicalStorageBuffer pointer and needs nothing more. But the same
	// address in PUSH CONSTANTS loads as a plain 64-bit scalar. So the compiler
	// emits the Int64 capability. Without this feature, every shader with an
	// address in its root fails to create. The failure is silent: a blank
	// frame, not an error.
	f2.features.shaderInt64 = vkTrue
	// Storage images are declared without a format qualifier, so one array serves every
	// format; writing through one needs this. Reads go through sampling instead.
	f2.features.shaderStorageImageWriteWithoutFormat = vkTrue

	extensions := []string{vkKhrSwapchainExtensionName, vkKhrUnifiedImageLayoutsExtensionName}
	ci := vkDeviceCreateInfo{
		sType:                vkStructureTypeDeviceCreateInfo,
		pNext:                unsafe.Pointer(f2), // features2 chain (pEnabledFeatures must be NULL when using it)
		queueCreateInfoCount: 1,
		pQueueCreateInfos: pinned(&pin, &vkDeviceQueueCreateInfo{
			sType:            vkStructureTypeDeviceQueueCreateInfo,
			queueFamilyIndex: cUint32(b.queueFamily),
			queueCount:       1,
			pQueuePriorities: pinned(&pin, new(cFloat(1))),
		}),
		enabledExtensionCount:   cUint32(len(extensions)),
		ppEnabledExtensionNames: cStrings(&pin, extensions),
	}
	var device vkDevice
	if r := vkCreateDevice(b.physicalDevice, &ci, nil, &device); r != vkSuccess {
		return r
	}
	var queue vkQueue
	vkGetDeviceQueue(device, cUint32(b.queueFamily), 0, &queue)
	b.device, b.queue = device, queue
	return vkSuccess
}

// Destroy removes a user (see gpu.Backend.Init), and with the last releases the device
// and instance.
func (b *Backend) Destroy() {
	if b.users > 1 {
		b.users--
		return
	}
	b.users = 0
	if b.device != nil {
		b.uninitialized = nil
		b.destroyCommands()
		b.destroyBindless()
		vkDestroyDevice(b.device, nil)
		b.device = nil
	}
	if b.instance != nil {
		vkDestroyInstance(b.instance, nil)
		b.instance = nil
	}
	b.pin.Unpin()
	b.scratch = nil
}

// InstanceHandle returns the VkInstance as a uintptr for native surface creation.
func (b *Backend) InstanceHandle() uintptr {
	return uintptr(unsafe.Pointer(b.instance))
}

// DeviceName returns the selected GPU's name (diagnostics).
func (b *Backend) DeviceName() string {
	return strings.GoString((*byte)(unsafe.Pointer(&b.properties.deviceName[0])))
}

// APIVersion returns the device's supported Vulkan version as (major, minor, patch).
func (b *Backend) APIVersion() (uint32, uint32, uint32) {
	v := uint32(b.properties.apiVersion)
	return (v >> 22) & 0x7F, (v >> 12) & 0x3FF, v & 0xFFF
}

// MaxDataSize is the largest draw/dispatch data this device accepts, in bytes.
func (b *Backend) MaxDataSize() int32 {
	return b.maxDataSize
}
