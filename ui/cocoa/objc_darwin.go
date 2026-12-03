//go:build darwin && cgo

package cocoa

import "github.com/bluescreen10/gamekit/internal/objc"

// The package sends its messages through package objc. These names keep the
// wrappers of AppKit short.
type (
	id           = objc.ID
	sel          = objc.Sel
	nsPoint      = objc.Point
	nsSize       = objc.Size
	nsRect       = objc.Rect
	nsRange      = objc.Range
	nsEdgeInsets = objc.EdgeInsets
	cmTime       = objc.CMTime
)
