//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlRenderPassDepthAttachmentDescriptor id

func (d mtlRenderPassDepthAttachmentDescriptor) setClearDepth(v float64) {
	objc.SendVD(objc.ID(d), selSetClearDepth, v)
}

func (d mtlRenderPassDepthAttachmentDescriptor) setDepthResolveFilter(v mtlMultisampleDepthResolveFilter) {
	objc.SendVO(objc.ID(d), selSetDepthResolveFilter, uintptr(v))
}

func (d mtlRenderPassDepthAttachmentDescriptor) setTexture(t mtlTexture) {
	mtlRenderPassAttachmentDescriptor(d).setTexture(t)
}

func (d mtlRenderPassDepthAttachmentDescriptor) setResolveTexture(t mtlTexture) {
	mtlRenderPassAttachmentDescriptor(d).setResolveTexture(t)
}

func (d mtlRenderPassDepthAttachmentDescriptor) setLoadAction(v mtlLoadAction) {
	mtlRenderPassAttachmentDescriptor(d).setLoadAction(v)
}

func (d mtlRenderPassDepthAttachmentDescriptor) setStoreAction(v mtlStoreAction) {
	mtlRenderPassAttachmentDescriptor(d).setStoreAction(v)
}
