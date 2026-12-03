//go:build darwin && cgo

package metal

import "github.com/bluescreen10/gamekit/internal/objc"

// mtlResidencySet keeps the backend's allocations resident for its command queue.
type mtlResidencySet id

func (s mtlResidencySet) release() {
	release(s)
}

func (s mtlResidencySet) addAllocation(allocation id) {
	objc.SendVO(objc.ID(s), selAddAllocation, uintptr(allocation))
}

func (s mtlResidencySet) removeAllocation(allocation id) {
	objc.SendVO(objc.ID(s), selRemoveAllocation, uintptr(allocation))
}

func (s mtlResidencySet) commit() {
	objc.SendV(objc.ID(s), selCommit)
}

func (s mtlResidencySet) requestResidency() {
	objc.SendV(objc.ID(s), selRequestResidency)
}

// enrol adds an allocation and immediately commits and requests its residency.
func (s mtlResidencySet) enrol(allocation id) {
	s.addAllocation(allocation)

	s.commit()

	s.requestResidency()
}

// unenrol removes an allocation and immediately commits the change.
func (s mtlResidencySet) unenrol(allocation id) {
	s.removeAllocation(allocation)

	s.commit()
}
