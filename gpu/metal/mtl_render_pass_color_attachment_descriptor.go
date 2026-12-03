//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlRenderPassColorAttachmentDescriptor id

func (d mtlRenderPassColorAttachmentDescriptor) setClearColor(red, green, blue, alpha float64) {
	objc.SendVC(objc.ID(d), selSetClearColor, objc.MTLClearColor{Red: red, Green: green, Blue: blue, Alpha: alpha})
}

func (d mtlRenderPassColorAttachmentDescriptor) setTexture(t mtlTexture) {
	mtlRenderPassAttachmentDescriptor(d).setTexture(t)
}

func (d mtlRenderPassColorAttachmentDescriptor) setResolveTexture(t mtlTexture) {
	mtlRenderPassAttachmentDescriptor(d).setResolveTexture(t)
}

func (d mtlRenderPassColorAttachmentDescriptor) setLoadAction(v mtlLoadAction) {
	mtlRenderPassAttachmentDescriptor(d).setLoadAction(v)
}

func (d mtlRenderPassColorAttachmentDescriptor) setStoreAction(v mtlStoreAction) {
	mtlRenderPassAttachmentDescriptor(d).setStoreAction(v)
}
