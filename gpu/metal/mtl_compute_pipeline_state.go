//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlComputePipelineState id

func (p mtlComputePipelineState) release() {
	release(p)
}

func (p mtlComputePipelineState) maxTotalThreadsPerThreadgroup() uint {
	return uint(objc.SendO(objc.ID(p), selMaxTotalThreadsPerThreadgroup))
}

func (p mtlComputePipelineState) reflection() id {
	return id(objc.SendO(objc.ID(p), selReflection))
}
