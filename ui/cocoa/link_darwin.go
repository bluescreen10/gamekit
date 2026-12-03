//go:build darwin && cgo

package cocoa

// The package links the frameworks that it uses, so that their classes and
// symbols exist when package objc looks them up. It has no C code.

/*
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore -framework UserNotifications -framework UniformTypeIdentifiers
#cgo LDFLAGS: -framework AVKit -framework AVFoundation -framework CoreMedia -framework CoreImage -framework WebKit
#cgo LDFLAGS: -framework GameController
*/
import "C"
