//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtl4RenderPassDescriptor id

func (d mtl4RenderPassDescriptor) release() {
	release(d)
}

func newMTL4RenderPassDescriptor() mtl4RenderPassDescriptor {
	return mtl4RenderPassDescriptor(newObject(classMTL4RenderPassDescriptor))
}

// clone returns an owned copy. The caller must release it.
func (d mtl4RenderPassDescriptor) clone() mtl4RenderPassDescriptor {
	return mtl4RenderPassDescriptor(id(objc.SendO(objc.ID(d), selCopy)))
}

func (d mtl4RenderPassDescriptor) colorAttachments() id {
	return id(objc.SendO(objc.ID(d), selColorAttachments))
}

func (d mtl4RenderPassDescriptor) depthAttachment() mtlRenderPassDepthAttachmentDescriptor {
	return mtlRenderPassDepthAttachmentDescriptor(objc.SendO(objc.ID(d), selDepthAttachment))
}
