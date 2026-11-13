//go:build linux && cgo

package gtk

import (
	"github.com/bluescreen10/gamekit/ui/internal/component"
	"time"
)

func (win *nativeWindow) fullscreenChanged(fullscreen bool) {
	if win.fullscreenTimer != 0 {
		gSourceRemove(win.fullscreenTimer)
		win.fullscreenTimer = 0
	}
	if fullscreen == win.fullscreen {
		return
	}
	win.fullscreen = fullscreen
	if !fullscreen {
		win.fullscreenTarget = false
		win.applyHints()
	}
	win.notify(component.FullscreenEvent{Fullscreen: fullscreen})
}

func (win *nativeWindow) fullscreenSettled(width, height int) bool {
	var geometry gdkRectangle
	if monitor := nativeMonitor(win); monitor != nil {
		monitor.geometry(&geometry)
	}
	screen := width >= int(geometry.width) && height >= int(geometry.height)-1
	if win.fullscreenState {
		return screen
	}
	if win.restoreTimer != 0 || win.restoreWidth > 0 {
		return width == win.restoreWidth && height == win.restoreHeight
	}
	return !screen
}

func (win *nativeWindow) restoreWindowed() bool {
	width, height := win.root.width(), win.root.height()
	win.restoreTries--
	reached := width == win.restoreWidth && height == win.restoreHeight
	if win.destroyed || win.fullscreenState || win.restoreTries <= 0 || reached {
		win.restoreTimer = 0
		if !reached {
			win.restoreWidth, win.restoreHeight = 0, 0
		}
		return false
	}
	win.gtkWindow().setDefaultSize(win.restoreWidth, win.restoreHeight+win.chromeHeight())
	scale := win.widget.scaleFactor()
	win.message("_NET_MOVERESIZE_WINDOW", [5]cLong{1 | (1 << 10) | (1 << 11) | (1 << 12), 0, 0, cLong(win.restoreWidth * scale), cLong((win.restoreHeight + win.chromeHeight()) * scale)})
	return true
}

func (win *nativeWindow) pollState() {
	if win.destroyed {
		return
	}
	fullscreen := win.state()&nativeStateFullscreen != 0
	if fullscreen == win.fullscreenState {
		return
	}
	win.fullscreenState = fullscreen
	if !fullscreen && win.windowedWidth > 0 {
		win.restoreWidth, win.restoreHeight = win.windowedWidth, win.windowedHeight
		win.windowedWidth, win.windowedHeight, win.restoreTries = 0, 0, 20
		if win.restoreTimer == 0 {
			win.restoreTimer = gTimeoutAddFull(0, 50, gtkSourceCallback(), newNativeCallback(win.restoreWindowed), gtkDestroyCallback())
		}
	}
	if win.fullscreenSettled(win.root.width(), win.root.height()) {
		win.fullscreenChanged(fullscreen)
		return
	}
	if win.fullscreenTimer != 0 {
		gSourceRemove(win.fullscreenTimer)
	}
	win.fullscreenTimer = gTimeoutAddFull(0, 1000, gtkSourceCallback(), newNativeCallback(func() bool {
		win.fullscreenTimer = 0
		win.fullscreenChanged(win.fullscreenState)
		return false
	}), gtkDestroyCallback())
}

func (win *nativeWindow) unminimize() {
	if win.state()&nativeStateMinimized == 0 {
		return
	}
	win.gtkWindow().unminimize()
	win.gtkWindow().present()
	pumpNativeUntil(func() bool {
		return win.state()&nativeStateMinimized == 0
	}, 2*time.Second)
}

func nativeScreenLocked() bool {
	bus := sessionBus()
	if bus == nil {
		return false
	}
	for _, service := range []struct{ name, path string }{{"org.gnome.ScreenSaver", "/org/gnome/ScreenSaver"}, {"org.freedesktop.ScreenSaver", "/org/freedesktop/ScreenSaver"}} {
		reply := bus.callSync(service.name, service.path, service.name, "GetActive", nil, nil, 1, 1000, nil, nil)
		if reply != nil {
			value := reply.childValue(0)
			locked := value.isBoolean()
			value.unref()
			reply.unref()
			if locked {
				return true
			}
		}
	}
	return false
}

func (win *nativeWindow) IsMinimized() bool {
	return win.state()&nativeStateMinimized != 0
}

// Minimize hides the window in the task bar, and waits up to one second for
// the window manager. It reports whether the window is minimized. A
// fullscreen window cannot minimize.
func (win *nativeWindow) Minimize() bool {
	if win.IsMinimized() {
		return true
	}
	if win.fullscreen {
		return false
	}
	if !win.widget.isMapped() {
		win.gtkWindow().present()
		pumpNativeUntil(win.mapped, time.Second)
	}
	win.gtkWindow().minimize()
	pumpNativeUntil(win.IsMinimized, time.Second)
	return win.IsMinimized()
}

func (win *nativeWindow) IsMaximized() bool {
	return !win.fullscreen && !win.IsMinimized() && win.state()&nativeStateMaximized != 0
}

// Maximize makes the window fill the work area. It reports false for a
// fullscreen window.
func (win *nativeWindow) Maximize() bool {
	if win.fullscreen {
		return false
	}
	win.unminimize()
	win.gtkWindow().maximize()
	if !win.widget.isMapped() {
		return true
	}

	// Some window managers drop a maximize request that comes soon after
	// another state change, so the backend asks one more time.
	isDone := func() bool {
		return win.state()&nativeStateMaximized != 0
	}
	pumpNativeUntil(isDone, time.Second)
	if !isDone() {
		win.gtkWindow().unmaximize()
		win.gtkWindow().maximize()
		pumpNativeUntil(isDone, 2*time.Second)
	}
	return true
}

// Restore ends the fullscreen, minimized and maximized states. It reports
// whether the window is not minimized after that.
func (win *nativeWindow) Restore() bool {
	if win.fullscreen || win.fullscreenTarget {
		win.fullscreenTarget = false
		win.gtkWindow().unfullscreen()
	}
	win.unminimize()
	if win.state()&nativeStateMaximized != 0 || win.gtkWindow().isMaximized() {
		win.gtkWindow().unmaximize()
		pumpNativeUntil(func() bool {
			return win.state()&nativeStateMaximized == 0
		}, time.Second)
	}
	return !win.IsMinimized()
}

func (win *nativeWindow) IsFullscreen() bool {
	return win.fullscreen
}

// SetFullscreen asks the window manager to enter or leave fullscreen. The
// change completes later, and the window reports it then. It returns false
// while the screen is locked, because the window manager drops the request.
func (win *nativeWindow) SetFullscreen(isFullscreen bool) bool {
	if win.widget.isMapped() && isFullscreen != win.fullscreen && nativeScreenLocked() {
		return false
	}
	win.fullscreenTarget = isFullscreen
	if isFullscreen && !win.fullscreen && !win.fullscreenState {
		win.windowedWidth, win.windowedHeight = win.Size()
	}
	if isFullscreen {
		win.applyHints()
		win.gtkWindow().fullscreen()
	} else {
		win.gtkWindow().unfullscreen()
	}
	return true
}
