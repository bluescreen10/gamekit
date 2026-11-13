//go:build linux && cgo

package gtk

import (
	"net/url"
	"strings"
	"sync"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// ---- Optional libraries ----

// webKitSymbols are the functions of WebKitGTK, which the backend loads when
// the application makes the first web view. Without the library, a web view
// is not supported.
var webKitSymbols struct {
	once    sync.Once
	library *gModule

	newView, loadURI, loadHTML, getURI unsafe.Pointer
	settings, scripts, stop            unsafe.Pointer
}

// optionalGTK holds functions that only newer versions of GTK have.
var optionalGTK struct {
	once    sync.Once
	library *gModule
	svg     unsafe.Pointer
}

func nativeModuleSymbol(module *gModule, name string) unsafe.Pointer {
	var symbol unsafe.Pointer
	module.symbol(name, &symbol)
	return symbol
}

// loadWebKit loads WebKitGTK and reports whether it has the functions that a
// web view needs.
func loadWebKit() bool {
	webKitSymbols.once.Do(func() {
		module := gModuleOpen(stringPointer("libwebkitgtk-6.0.so.4"), 0)
		if module == nil {
			return
		}
		webKitSymbols.library = module
		webKitSymbols.newView = nativeModuleSymbol(module, "webkit_web_view_new")
		webKitSymbols.loadURI = nativeModuleSymbol(module, "webkit_web_view_load_uri")
		webKitSymbols.loadHTML = nativeModuleSymbol(module, "webkit_web_view_load_html")
		webKitSymbols.getURI = nativeModuleSymbol(module, "webkit_web_view_get_uri")
		webKitSymbols.settings = nativeModuleSymbol(module, "webkit_web_view_get_settings")
		webKitSymbols.scripts = nativeModuleSymbol(module, "webkit_settings_set_enable_javascript")
		webKitSymbols.stop = nativeModuleSymbol(module, "webkit_web_view_stop_loading")
	})
	return webKitSymbols.newView != nil && webKitSymbols.loadURI != nil && webKitSymbols.loadHTML != nil &&
		webKitSymbols.getURI != nil
}

func loadOptionalGTK() {
	optionalGTK.once.Do(func() {
		optionalGTK.library = gModuleOpen(stringPointer("libgtk-4.so.1"), 0)
		if optionalGTK.library != nil {
			optionalGTK.svg = nativeModuleSymbol(optionalGTK.library, "gtk_svg_new_from_bytes")
		}
	})
}

// ---- Web views ----

// NewWebView makes a web view, or returns nil when WebKitGTK is not
// installed.
func (win *nativeWindow) NewWebView(allowsScripts bool) component.NativeView {
	if !loadWebKit() {
		return nil
	}
	web := newWebkitWebView()
	if web == nil {
		return nil
	}
	if webKitSymbols.settings != nil && webKitSymbols.scripts != nil {
		web.settings().setEnableJavaScript(allowsScripts)
	}
	return componentView(newView(win, web.asWidget(), nil, kindWeb))
}

func (view *nativeView) webView() *webkitWebView {
	return (*webkitWebView)(unsafe.Pointer(view.outer))
}

// LoadURL loads an address. It reports false for an address without a scheme.
func (view *nativeView) LoadURL(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme == "" {
		return false
	}
	webkitWebViewLoadURI(view.webView(), stringPointer(address))
	return true
}

func (view *nativeView) LoadHTML(html string) {
	webkitWebViewLoadHTML(view.webView(), stringPointer(html), nil)
}

func (view *nativeView) WebViewURL() string {
	return goString(webkitWebViewGetURI(view.webView()))
}

// ReleaseWebView stops the page that loads before the view goes away.
func (view *nativeView) ReleaseWebView() {
	if webKitSymbols.stop != nil {
		view.webView().stopLoading()
	}
}

// ---- Videos ----

type videoState struct {
	stream *gtkMediaStream
}

func (video *videoState) releaseNative() {
	video.stream.pause()
	objectUnref(video.stream)
}

// NewVideo makes a video player for a file path or a URL. Without controls it
// is a picture of the video.
func (win *nativeWindow) NewVideo(source string, showsControls, autoplays, isMuted bool) component.NativeView {
	var file *gFile
	if strings.Contains(source, "://") {
		file = gFileNewForURI(stringPointer(source))
	} else {
		file = gFileNewForPath(stringPointer(source))
	}
	stream := gtkMediaFileNewForFile(file)
	objectUnref(file)
	stream.setMuted(isMuted)

	var widget *gtkWidget
	if showsControls {
		widget = newGTKVideo()
		widget.asVideo().setMediaStream(stream)
	} else {
		widget = newGTKPictureForPaintable(stream.asPaintable())
		widget.asPicture().setContentFit(gtkContentFitContain)
	}
	view := newView(win, widget, nil, kindVideo)
	view.state = &videoState{stream: stream}
	if autoplays {
		stream.play()
	}
	return componentView(view)
}

func (view *nativeView) PlayVideo(plays bool) {
	stream := view.state.(*videoState).stream
	if plays {
		stream.play()
	} else {
		stream.pause()
	}
}

func (view *nativeView) IsVideoPlaying() bool {
	return view.state.(*videoState).stream.isPlaying()
}

// VideoPosition returns the position in seconds. GTK counts in microseconds.
func (view *nativeView) VideoPosition() float64 {
	return float64(view.state.(*videoState).stream.timestamp()) / 1e6
}

func (view *nativeView) VideoDuration() float64 {
	return float64(view.state.(*videoState).stream.duration()) / 1e6
}

func (view *nativeView) SeekVideo(seconds float64) {
	if stream := view.state.(*videoState).stream; stream.isSeekable() {
		stream.seek(int64(max(0, seconds) * 1e6))
	}
}

func (view *nativeView) ReleaseVideo() {
	view.PlayVideo(false)
}

// ---- Icons ----

func (win *nativeWindow) NewIconView() component.NativeView {
	return componentView(newView(win, widgetWithRole(gtkImageGetType(), gtkAccessibleRoleImg), nil, kindIcon))
}

// SetIcon shows an image at a size, with a semantic color. An icon without a
// name is hidden from assistive technologies.
func (view *nativeView) SetIcon(source ui.IconSource, width, height, tint int, name string) {
	image := nativeIcon(source, float64(max(width, height)))
	defer releaseIcon(image)
	size := max(width, height)
	if size <= 0 {
		size = 16
	}
	view.outer.asImage().setFromPaintable(image)
	view.outer.asImage().setPixelSize(size)

	rule := ""
	if color := semanticCSSColor(tint); color != "" {
		rule = "color: " + color + ";"
	}
	setNativeCSS("image."+nativeWidgetCSSClass(view), rule)

	if name != "" {
		setAccessibleText(view.outer, gtkAccessiblePropertyLabel, name)
	}
	setAccessibleBoolState(view.outer, gtkAccessibleStateHidden, name == "")
}

// ---- Vector images ----

func (win *nativeWindow) NewVectorImage() component.NativeView {
	widget := widgetWithRole(gtkPictureGetType(), gtkAccessibleRoleImg)
	widget.asPicture().setContentFit(gtkContentFitContain)
	return componentView(newView(win, widget, nil, kindVector))
}

// decodeVectorImage returns a paintable for SVG data, or nil. The SVG renderer
// of GTK is in newer versions only, so the texture loader is the fallback.
func decodeVectorImage(source []byte) *gdkPaintable {
	bytes := gBytesNew(unsafe.Pointer(unsafe.SliceData(source)), gSize(len(source)))
	defer bytes.unref()

	loadOptionalGTK()
	if optionalGTK.svg != nil {
		if paintable := gtkSvgNewFromBytes(bytes); paintable != nil {
			if paintable.intrinsicWidth() > 0 {
				return paintable
			}
			objectUnref(paintable)
		}
	}

	var failure *gError
	texture := newGDKTextureFromBytes(bytes, &failure)
	if failure != nil {
		failure.free()
	}
	if texture == nil {
		return nil
	}
	return texture.asPaintable()
}

// SetVectorImage shows an SVG image and returns its size. ok is false when GTK
// cannot decode the image.
func (view *nativeView) SetVectorImage(source []byte, label string) (width, height float64, ok bool) {
	if len(source) == 0 {
		return 0, 0, false
	}
	paintable := decodeVectorImage(source)
	if paintable == nil {
		return 0, 0, false
	}
	defer objectUnref(paintable)

	view.outer.asPicture().setPaintable(paintable)
	if label != "" {
		setAccessibleText(view.outer, gtkAccessiblePropertyLabel, label)
	}
	return float64(paintable.intrinsicWidth()), float64(paintable.intrinsicHeight()), true
}

// ---- Animated images ----

// animationState is the state of an animated image: a picture that shows one
// frame after the other.
type animationState struct {
	view      *nativeView
	frames    []*gdkPaintable
	durations []float64
	repeats   bool
	isPlaying bool
	index     int
	// shownAt is the frame time when the current frame came, or 0.
	shownAt int64
	// tick is the tick callback that changes the frames, or 0.
	tick cUint
}

// defaultFrameSeconds is the time of a frame that has no duration.
const defaultFrameSeconds = 0.1

func (animation *animationState) releaseNative() {
	for _, frame := range animation.frames {
		releaseIcon(frame)
	}
}

func (win *nativeWindow) NewAnimatedImage(frames []ui.AnimationFrame, repeats bool) component.NativeView {
	widget := widgetWithRole(gtkPictureGetType(), gtkAccessibleRoleImg)
	widget.asPicture().setContentFit(gtkContentFitContain)
	animation := &animationState{
		frames:    make([]*gdkPaintable, len(frames)),
		durations: make([]float64, len(frames)),
		repeats:   repeats,
	}
	for i, frame := range frames {
		animation.frames[i] = nativeIcon(ui.IconSource{Image: frame.Image}, 0)
		animation.durations[i] = frame.Duration.Seconds()
	}
	if len(frames) > 0 {
		widget.asPicture().setPaintable(animation.frames[0])
	}
	animation.view = newView(win, widget, nil, kindAnimation)
	animation.view.state = animation
	return componentView(animation.view)
}

// advance shows the next frame when the time of the current frame is over. It
// returns false to stop the tick callback.
func (animation *animationState) advance(clock *gdkFrameClock) bool {
	if !animation.isPlaying || len(animation.frames) < 2 {
		animation.tick = 0
		return false
	}
	now := clock.frameTime()
	if animation.shownAt == 0 {
		animation.shownAt = now
	}
	duration := animation.durations[animation.index]
	if duration <= 0 {
		duration = defaultFrameSeconds
	}
	if now-animation.shownAt < int64(duration*1e6) {
		return true
	}

	animation.shownAt = now
	if animation.index+1 >= len(animation.frames) && !animation.repeats {
		animation.isPlaying = false
		animation.tick = 0
		return false
	}
	animation.index = (animation.index + 1) % len(animation.frames)
	animation.view.outer.asPicture().setPaintable(animation.frames[animation.index])
	return true
}

// PlayAnimation starts or stops the animation. An animation that ended starts
// again from its first frame.
func (view *nativeView) PlayAnimation(plays bool) {
	animation := view.state.(*animationState)
	animation.isPlaying = plays && len(animation.frames) > 1
	if !animation.isPlaying || animation.tick != 0 {
		return
	}
	if !animation.repeats && animation.index+1 >= len(animation.frames) {
		animation.index = 0
		view.outer.asPicture().setPaintable(animation.frames[0])
	}
	animation.shownAt = 0
	animation.tick = gtkWidgetAddTickCallback(view.outer, gtkTickCallbackAddress(),
		newNativeCallback(animation.advance), gtkDestroyCallback())
}

func (view *nativeView) IsAnimationPlaying() bool {
	return view.state.(*animationState).isPlaying
}
