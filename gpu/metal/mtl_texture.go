//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlTexture id

func (t mtlTexture) setLabel(label string) {
	setLabel(t, label)
}

func (t mtlTexture) gpuResourceID() uint64 {
	return uint64(objc.SendO(objc.ID(t), selGPUResourceID))
}

func (t mtlTexture) width() uint {
	return uint(objc.SendO(objc.ID(t), selWidth))
}

func (t mtlTexture) height() uint {
	return uint(objc.SendO(objc.ID(t), selHeight))
}

func (t mtlTexture) pixelFormat() mtlPixelFormat {
	return mtlPixelFormat(objc.SendO(objc.ID(t), selPixelFormat))
}

func (t mtlTexture) newTextureViewWithPixelFormat(format mtlPixelFormat, textureType mtlTextureType, firstLevel, levels, firstSlice, slices uint) mtlTexture {
	return mtlTexture(objc.SendOOONN(objc.ID(t), selNewTextureViewWithPixelFormatTextureTypeLevelsSlices, uintptr(format), uintptr(textureType), objc.Range{Location: firstLevel, Length: levels}, objc.Range{Location: firstSlice, Length: slices}))
}
