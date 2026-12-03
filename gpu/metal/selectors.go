//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

// The package looks up each selector and each class of a framework once, when
// it initializes. A selector variable is sel and the parts of the selector,
// each with a capital letter: initWithFrame: is selInitWithFrame, and gpuAddress
// is selGPUAddress. A class variable is class and the name of the class.
var (
	classCAMetalLayer = objc.Class("CAMetalLayer")

	classMTL4ArgumentTableDescriptor       = objc.Class("MTL4ArgumentTableDescriptor")
	classMTL4CommandAllocatorDescriptor    = objc.Class("MTL4CommandAllocatorDescriptor")
	classMTL4CommitOptions                 = objc.Class("MTL4CommitOptions")
	classMTL4CompilerDescriptor            = objc.Class("MTL4CompilerDescriptor")
	classMTL4ComputePipelineDescriptor     = objc.Class("MTL4ComputePipelineDescriptor")
	classMTL4CounterHeapDescriptor         = objc.Class("MTL4CounterHeapDescriptor")
	classMTL4LibraryFunctionDescriptor     = objc.Class("MTL4LibraryFunctionDescriptor")
	classMTL4PipelineOptions               = objc.Class("MTL4PipelineOptions")
	classMTL4RenderPassDescriptor          = objc.Class("MTL4RenderPassDescriptor")
	classMTL4RenderPipelineDescriptor      = objc.Class("MTL4RenderPipelineDescriptor")
	classMTL4SpecializedFunctionDescriptor = objc.Class("MTL4SpecializedFunctionDescriptor")
	classMTLCompileOptions                 = objc.Class("MTLCompileOptions")
	classMTLDepthStencilDescriptor         = objc.Class("MTLDepthStencilDescriptor")
	classMTLFunctionConstantValues         = objc.Class("MTLFunctionConstantValues")
	classMTLResidencySetDescriptor         = objc.Class("MTLResidencySetDescriptor")
	classMTLSamplerDescriptor              = objc.Class("MTLSamplerDescriptor")
	classMTLTextureDescriptor              = objc.Class("MTLTextureDescriptor")

	classNSString = objc.Class("NSString")

	selAddAllocation          = objc.Selector("addAllocation:")
	selAddFeedbackHandler     = objc.Selector("addFeedbackHandler:")
	selAddResidencySet        = objc.Selector("addResidencySet:")
	selAllValues              = objc.Selector("allValues")
	selAlloc                  = objc.Selector("alloc")
	selArgumentBuffersSupport = objc.Selector("argumentBuffersSupport")
	selAutorelease            = objc.Selector("autorelease")

	selBackingScaleFactor              = objc.Selector("backingScaleFactor")
	selBeginCommandBufferWithAllocator = objc.Selector("beginCommandBufferWithAllocator:")
	selBindings                        = objc.Selector("bindings")
	selBounds                          = objc.Selector("bounds")
	selBufferDataSize                  = objc.Selector("bufferDataSize")
	selBytes                           = objc.Selector("bytes")

	selColorAttachments      = objc.Selector("colorAttachments")
	selCommit                = objc.Selector("commit")
	selCommitCountOptions    = objc.Selector("commit:count:options:")
	selComputeCommandEncoder = objc.Selector("computeCommandEncoder")
	selContentView           = objc.Selector("contentView")
	selContents              = objc.Selector("contents")
	selCopy                  = objc.Selector("copy")

	selCopyFromBufferSourceOffsetSourceBytesPerRowSourceBytesPerImageSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin = objc.Selector("copyFromBuffer:sourceOffset:sourceBytesPerRow:sourceBytesPerImage:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:")

	selCopyFromBufferSourceOffsetToBufferDestinationOffsetSize = objc.Selector("copyFromBuffer:sourceOffset:toBuffer:destinationOffset:size:")

	selCopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToBufferDestinationOffsetDestinationBytesPerRowDestinationBytesPerImage = objc.Selector("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:")

	selCopyFromTextureSourceSliceSourceLevelSourceOriginSourceSizeToTextureDestinationSliceDestinationLevelDestinationOrigin = objc.Selector("copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toTexture:destinationSlice:destinationLevel:destinationOrigin:")

	selCount = objc.Selector("count")

	selDepthAttachment                           = objc.Selector("depthAttachment")
	selDispatchThreadgroupsThreadsPerThreadgroup = objc.Selector("dispatchThreadgroups:threadsPerThreadgroup:")

	selDispatchThreadgroupsWithIndirectBufferThreadsPerThreadgroup = objc.Selector("dispatchThreadgroupsWithIndirectBuffer:threadsPerThreadgroup:")

	selDrawIndexedPrimitivesIndexCountIndexTypeIndexBufferIndexBufferLengthInstanceCountBaseVertexBaseInstance = objc.Selector("drawIndexedPrimitives:indexCount:indexType:indexBuffer:indexBufferLength:instanceCount:baseVertex:baseInstance:")

	selDrawIndexedPrimitivesIndexTypeIndexBufferIndexBufferLengthIndirectBuffer = objc.Selector("drawIndexedPrimitives:indexType:indexBuffer:indexBufferLength:indirectBuffer:")

	selDrawPrimitivesVertexStartVertexCountInstanceCountBaseInstance = objc.Selector("drawPrimitives:vertexStart:vertexCount:instanceCount:baseInstance:")

	selDrawableSize = objc.Selector("drawableSize")

	selEndCommandBuffer = objc.Selector("endCommandBuffer")
	selEndEncoding      = objc.Selector("endEncoding")
	selError            = objc.Selector("error")

	selFragmentBindings            = objc.Selector("fragmentBindings")
	selFunctionConstantsDictionary = objc.Selector("functionConstantsDictionary")

	selGPUAddress    = objc.Selector("gpuAddress")
	selGPUEndTime    = objc.Selector("GPUEndTime")
	selGPUResourceID = objc.Selector("gpuResourceID")
	selGPUStartTime  = objc.Selector("GPUStartTime")

	selHasUnifiedMemory = objc.Selector("hasUnifiedMemory")
	selHeight           = objc.Selector("height")

	selIndex                       = objc.Selector("index")
	selInit                        = objc.Selector("init")
	selInitWithBytesLengthEncoding = objc.Selector("initWithBytes:length:encoding:")
	selInvalidateCounterRange      = objc.Selector("invalidateCounterRange:")
	selIsKindOfClass               = objc.Selector("isKindOfClass:")
	selIsUsed                      = objc.Selector("isUsed")

	selLayer                = objc.Selector("layer")
	selLength               = objc.Selector("length")
	selLocalizedDescription = objc.Selector("localizedDescription")

	selMaxArgumentBufferSamplerCount = objc.Selector("maxArgumentBufferSamplerCount")
	selMaxBufferLength               = objc.Selector("maxBufferLength")
	selMaxTotalThreadsPerThreadgroup = objc.Selector("maxTotalThreadsPerThreadgroup")

	selName                                   = objc.Selector("name")
	selNew                                    = objc.Selector("new")
	selNewArgumentTableWithDescriptorError    = objc.Selector("newArgumentTableWithDescriptor:error:")
	selNewBufferWithLengthOptions             = objc.Selector("newBufferWithLength:options:")
	selNewCommandAllocatorWithDescriptorError = objc.Selector("newCommandAllocatorWithDescriptor:error:")
	selNewCommandBuffer                       = objc.Selector("newCommandBuffer")
	selNewCompilerWithDescriptorError         = objc.Selector("newCompilerWithDescriptor:error:")

	selNewComputePipelineStateWithDescriptorCompilerTaskOptionsError = objc.Selector("newComputePipelineStateWithDescriptor:compilerTaskOptions:error:")

	selNewCounterHeapWithDescriptorError  = objc.Selector("newCounterHeapWithDescriptor:error:")
	selNewDepthStencilStateWithDescriptor = objc.Selector("newDepthStencilStateWithDescriptor:")
	selNewFence                           = objc.Selector("newFence")
	selNewFunctionWithName                = objc.Selector("newFunctionWithName:")
	selNewLibraryWithDataError            = objc.Selector("newLibraryWithData:error:")
	selNewLibraryWithSourceOptionsError   = objc.Selector("newLibraryWithSource:options:error:")
	selNewMTL4CommandQueue                = objc.Selector("newMTL4CommandQueue")

	selNewRenderPipelineStateWithDescriptorCompilerTaskOptionsError = objc.Selector("newRenderPipelineStateWithDescriptor:compilerTaskOptions:error:")

	selNewResidencySetWithDescriptorError = objc.Selector("newResidencySetWithDescriptor:error:")
	selNewSamplerStateWithDescriptor      = objc.Selector("newSamplerStateWithDescriptor:")
	selNewSharedEvent                     = objc.Selector("newSharedEvent")

	selNewTextureViewWithPixelFormatTextureTypeLevelsSlices = objc.Selector("newTextureViewWithPixelFormat:textureType:levels:slices:")

	selNewTextureWithDescriptor = objc.Selector("newTextureWithDescriptor:")
	selNextDrawable             = objc.Selector("nextDrawable")

	selObjectAtIndex            = objc.Selector("objectAtIndex:")
	selObjectAtIndexedSubscript = objc.Selector("objectAtIndexedSubscript:")

	selPixelFormat = objc.Selector("pixelFormat")
	selPresent     = objc.Selector("present")

	selReflection                         = objc.Selector("reflection")
	selRelease                            = objc.Selector("release")
	selRemoveAllocation                   = objc.Selector("removeAllocation:")
	selRenderCommandEncoderWithDescriptor = objc.Selector("renderCommandEncoderWithDescriptor:")
	selRequestResidency                   = objc.Selector("requestResidency")
	selReset                              = objc.Selector("reset")
	selResolveCounterRange                = objc.Selector("resolveCounterRange:")
	selRetain                             = objc.Selector("retain")

	selSampleTimestampsGPUTimestamp   = objc.Selector("sampleTimestamps:gpuTimestamp:")
	selSetAddressAtIndex              = objc.Selector("setAddress:atIndex:")
	selSetAlphaBlendOperation         = objc.Selector("setAlphaBlendOperation:")
	selSetArgumentTable               = objc.Selector("setArgumentTable:")
	selSetArgumentTableAtStages       = objc.Selector("setArgumentTable:atStages:")
	selSetArrayLength                 = objc.Selector("setArrayLength:")
	selSetBlendingState               = objc.Selector("setBlendingState:")
	selSetClearColor                  = objc.Selector("setClearColor:")
	selSetClearDepth                  = objc.Selector("setClearDepth:")
	selSetColorStoreActionAtIndex     = objc.Selector("setColorStoreAction:atIndex:")
	selSetCompareFunction             = objc.Selector("setCompareFunction:")
	selSetComputeFunctionDescriptor   = objc.Selector("setComputeFunctionDescriptor:")
	selSetComputePipelineState        = objc.Selector("setComputePipelineState:")
	selSetConstantValueTypeAtIndex    = objc.Selector("setConstantValue:type:atIndex:")
	selSetConstantValues              = objc.Selector("setConstantValues:")
	selSetContentsScale               = objc.Selector("setContentsScale:")
	selSetCount                       = objc.Selector("setCount:")
	selSetCullMode                    = objc.Selector("setCullMode:")
	selSetDepth                       = objc.Selector("setDepth:")
	selSetDepthBiasSlopeScaleClamp    = objc.Selector("setDepthBias:slopeScale:clamp:")
	selSetDepthCompareFunction        = objc.Selector("setDepthCompareFunction:")
	selSetDepthResolveFilter          = objc.Selector("setDepthResolveFilter:")
	selSetDepthStencilState           = objc.Selector("setDepthStencilState:")
	selSetDepthStoreAction            = objc.Selector("setDepthStoreAction:")
	selSetDepthWriteEnabled           = objc.Selector("setDepthWriteEnabled:")
	selSetDestinationAlphaBlendFactor = objc.Selector("setDestinationAlphaBlendFactor:")
	selSetDestinationRGBBlendFactor   = objc.Selector("setDestinationRGBBlendFactor:")
	selSetDevice                      = objc.Selector("setDevice:")
	selSetDisplaySyncEnabled          = objc.Selector("setDisplaySyncEnabled:")
	selSetDrawableSize                = objc.Selector("setDrawableSize:")
	selSetFragmentFunctionDescriptor  = objc.Selector("setFragmentFunctionDescriptor:")
	selSetFramebufferOnly             = objc.Selector("setFramebufferOnly:")
	selSetFrontFacingWinding          = objc.Selector("setFrontFacingWinding:")
	selSetFunctionDescriptor          = objc.Selector("setFunctionDescriptor:")
	selSetHeight                      = objc.Selector("setHeight:")
	selSetLabel                       = objc.Selector("setLabel:")
	selSetLanguageVersion             = objc.Selector("setLanguageVersion:")
	selSetLayer                       = objc.Selector("setLayer:")
	selSetLibrary                     = objc.Selector("setLibrary:")
	selSetLoadAction                  = objc.Selector("setLoadAction:")
	selSetMagFilter                   = objc.Selector("setMagFilter:")
	selSetMaxAnisotropy               = objc.Selector("setMaxAnisotropy:")
	selSetMaxBufferBindCount          = objc.Selector("setMaxBufferBindCount:")
	selSetMinFilter                   = objc.Selector("setMinFilter:")
	selSetMipFilter                   = objc.Selector("setMipFilter:")
	selSetMipmapLevelCount            = objc.Selector("setMipmapLevelCount:")
	selSetName                        = objc.Selector("setName:")
	selSetOptions                     = objc.Selector("setOptions:")
	selSetPixelFormat                 = objc.Selector("setPixelFormat:")
	selSetRAddressMode                = objc.Selector("setRAddressMode:")
	selSetRasterSampleCount           = objc.Selector("setRasterSampleCount:")
	selSetRenderPipelineState         = objc.Selector("setRenderPipelineState:")
	selSetResolveTexture              = objc.Selector("setResolveTexture:")
	selSetRgbBlendOperation           = objc.Selector("setRgbBlendOperation:")
	selSetSAddressMode                = objc.Selector("setSAddressMode:")
	selSetSampleCount                 = objc.Selector("setSampleCount:")
	selSetScissorRect                 = objc.Selector("setScissorRect:")
	selSetShaderReflection            = objc.Selector("setShaderReflection:")
	selSetSourceAlphaBlendFactor      = objc.Selector("setSourceAlphaBlendFactor:")
	selSetSourceRGBBlendFactor        = objc.Selector("setSourceRGBBlendFactor:")
	selSetStorageMode                 = objc.Selector("setStorageMode:")
	selSetStoreAction                 = objc.Selector("setStoreAction:")
	selSetSupportArgumentBuffers      = objc.Selector("setSupportArgumentBuffers:")
	selSetTAddressMode                = objc.Selector("setTAddressMode:")
	selSetTexture                     = objc.Selector("setTexture:")
	selSetTextureType                 = objc.Selector("setTextureType:")
	selSetType                        = objc.Selector("setType:")
	selSetUsage                       = objc.Selector("setUsage:")
	selSetVertexFunctionDescriptor    = objc.Selector("setVertexFunctionDescriptor:")
	selSetViewport                    = objc.Selector("setViewport:")
	selSetWantsLayer                  = objc.Selector("setWantsLayer:")
	selSetWidth                       = objc.Selector("setWidth:")
	selSetWriteMask                   = objc.Selector("setWriteMask:")
	selSignalDrawable                 = objc.Selector("signalDrawable:")
	selSignalEventValue               = objc.Selector("signalEvent:value:")
	selSupportsFamily                 = objc.Selector("supportsFamily:")

	selTexture = objc.Selector("texture")
	selType    = objc.Selector("type")

	selUTF8String                    = objc.Selector("UTF8String")
	selUpdateFenceAfterEncoderStages = objc.Selector("updateFence:afterEncoderStages:")

	selVertexBindings = objc.Selector("vertexBindings")

	selWaitForFenceBeforeEncoderStages = objc.Selector("waitForFence:beforeEncoderStages:")
	selWaitUntilSignaledValueTimeoutMS = objc.Selector("waitUntilSignaledValue:timeoutMS:")
	selWidth                           = objc.Selector("width")
	selWindow                          = objc.Selector("window")

	selWriteTimestampWithGranularityAfterStageIntoHeapAtIndex = objc.Selector("writeTimestampWithGranularity:afterStage:intoHeap:atIndex:")

	selWriteTimestampWithGranularityIntoHeapAtIndex = objc.Selector("writeTimestampWithGranularity:intoHeap:atIndex:")
)
