//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

// mtlDrawable wraps a CAMetalDrawable, which extends MTLDrawable with a texture.
type mtlDrawable id

func (d mtlDrawable) release() {
	release(d)
}

func (d mtlDrawable) retain() mtlDrawable {
	return mtlDrawable(retain(id(d)))
}

func (d mtlDrawable) texture() mtlTexture {
	return mtlTexture(objc.SendO(objc.ID(d), selTexture))
}

func (d mtlDrawable) present() {
	objc.SendV(objc.ID(d), selPresent)
}
