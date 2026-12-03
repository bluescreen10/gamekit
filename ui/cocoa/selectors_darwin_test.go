//go:build darwin && cgo

package cocoa

import "github.com/bluescreen10/gamekit/internal/objc"

// The package looks up each selector and each class of a framework once, when
// it initializes. A selector variable is sel and the parts of the selector,
// each with a capital letter: initWithFrame: is selInitWithFrame, and gpuAddress
// is selGPUAddress. A class variable is class and the name of the class.
var (
	classCATransaction = objc.Class("CATransaction")

	selDisplayIfNeeded = objc.Selector("displayIfNeeded")

	selFlush = objc.Selector("flush")

	selPerformAsCurrentDrawingAppearance = objc.Selector("performAsCurrentDrawingAppearance:")

	selRenderInContext = objc.Selector("renderInContext:")
)
