//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlSamplerState id

func (s mtlSamplerState) gpuResourceID() uint64 {
	return uint64(objc.SendO(objc.ID(s), selGPUResourceID))
}
