//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlRenderPassAttachmentDescriptor id

func (d mtlRenderPassAttachmentDescriptor) setTexture(t mtlTexture) {
	objc.SendVO(objc.ID(d), selSetTexture, uintptr(t))
}

func (d mtlRenderPassAttachmentDescriptor) setResolveTexture(t mtlTexture) {
	objc.SendVO(objc.ID(d), selSetResolveTexture, uintptr(t))
}

func (d mtlRenderPassAttachmentDescriptor) setLoadAction(v mtlLoadAction) {
	objc.SendVO(objc.ID(d), selSetLoadAction, uintptr(v))
}

func (d mtlRenderPassAttachmentDescriptor) setStoreAction(v mtlStoreAction) {
	objc.SendVO(objc.ID(d), selSetStoreAction, uintptr(v))
}
