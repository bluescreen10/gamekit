//go:build darwin && cgo

package objc_test

import (
	"runtime"
	"testing"
	"time"

	"github.com/bluescreen10/gamekit/internal/objc"
)

// growStack makes the stack of the goroutine larger, so that the garbage
// collector can shrink it later.
//
//go:noinline
func growStack(depth int) byte {
	var frame [1024]byte
	if depth > 0 {
		frame[depth] = growStack(depth - 1)
	}
	return frame[0]
}

// TestAutoreleasePoolSurvivesStackShrink opens pools while the garbage collector
// shrinks the stack of the goroutine. If Go sees the token of a pool as a
// pointer, the runtime stops the test program with "invalid pointer found on
// stack".
func TestAutoreleasePoolSurvivesStackShrink(t *testing.T) {
	deadline := time.Now().Add(2 * time.Second)
	done := make(chan struct{})

	go func() {
		defer close(done)
		// A pool must drain on the thread that started it.
		runtime.LockOSThread()

		for time.Now().Before(deadline) {
			growStack(32)
			for range 2000 {
				objc.AutoreleasePool()()
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		default:
			runtime.GC()
		}
	}
}
