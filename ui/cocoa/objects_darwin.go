//go:build darwin && cgo

package cocoa

import "sync"

// The objects of the classes that Go defines keep their Go state here, by
// object. A method of such a class finds its state with boundObject.

var (
	boundMu sync.RWMutex
	bound   = map[id]any{}
)

// bindObject gives an object its Go state.
func bindObject(object id, state any) {
	boundMu.Lock()
	bound[object] = state
	boundMu.Unlock()
}

// unbindObject removes the Go state of an object, before it goes away.
func unbindObject(object id) {
	boundMu.Lock()
	delete(bound, object)
	boundMu.Unlock()
}

// boundObject returns the Go state of an object, or nil.
func boundObject(object id) any {
	boundMu.RLock()
	defer boundMu.RUnlock()
	return bound[object]
}
