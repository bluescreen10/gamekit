//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

type mtlLibrary id

func (l mtlLibrary) newFunctionWithName(name id) id {
	return id(objc.SendOO(objc.ID(l), selNewFunctionWithName, uintptr(name)))
}
