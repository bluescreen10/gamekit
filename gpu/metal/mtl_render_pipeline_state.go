//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlRenderPipelineState id

func (p mtlRenderPipelineState) reflection() id {
	return id(objc.SendO(objc.ID(p), selReflection))
}
