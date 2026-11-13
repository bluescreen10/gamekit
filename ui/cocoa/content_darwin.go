//go:build darwin && cgo

package cocoa

import (
	"math"
	"strings"
	"sync"
	"unsafe"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/internal/component"
)

// The views below show content: icons, rich text and Markdown documents,
// vector and animated images, video, and web pages.

// nsImageScaleProportionallyUpOrDown scales an image to fit its view and
// keeps its aspect ratio.
const nsImageScaleProportionallyUpOrDown = 3

// newImageViewOf makes an image view of a class that scales its image to fit.
func newImageViewOf(class id) nsImageView {
	view := nsImageView{nsControl{newView(class, nsRect{})}}
	sendVO(view.id, selector("setImageScaling:"), nsImageScaleProportionallyUpOrDown)
	return view
}

// setImageLabel names an image for assistive technologies. An image without
// a name is not an element.
func setImageLabel(view nsView, label string) {
	sendVO(view.id, selector("setAccessibilityElement:"), boolArgument(label != ""))
	var text uintptr
	if label != "" {
		text = uintptr(newString(label).id)
	}
	sendVO(view.id, selector("setAccessibilityLabel:"), text)
	view.setAccessibilityRole("NSAccessibilityImageRole")
}

// ---- Icon ----

// iconView is the state of GKIconView: the size that the icon prefers.
type iconView struct {
	preferred nsSize
}

var iconViewClass = sync.OnceValue(func() id {
	return defineClass("GKIconView", "NSImageView", nil,
		method{"fittingSize", "s:", func(self id) nsSize {
			if state, ok := boundObject(self).(*iconView); ok && state.preferred.width > 0 {
				return state.preferred
			}
			if image := (nsImageView{nsControl{nsView{nsResponder{nsObject{self}}}}}).image(); !image.isNil() {
				return image.size()
			}
			return nsSize{width: 16, height: 16}
		}},
	)
})

func (win *nativeWindow) NewIconView() component.NativeView {
	view := newImageViewOf(iconViewClass())
	bindObject(view.id, &iconView{})
	return componentView(win.adoptNewView(view.nsView))
}

// SetIcon shows an image at a size, with a semantic color and a name for
// assistive technologies.
func (view *nativeView) SetIcon(source ui.IconSource, width, height, tint int, name string) {
	defer autoreleasePool()()
	icon := nsImageView{nsControl{nsView{nsResponder{nsObject{view.object}}}}}
	image := iconImage(source, float64(max(width, height)))
	if !image.isNil() {
		image.autorelease()
	}
	icon.setImage(image)
	if state, ok := boundObject(icon.id).(*iconView); ok {
		state.preferred = nsSize{width: float64(width), height: float64(height)}
	}
	icon.setContentTintColor(semanticColor(tint))
	setImageLabel(icon.nsView, name)
}

// ---- Text documents ----

// document is the state of GKDocument, a scroll view with a text view of
// rich text or of Markdown.
type document struct {
	text       id
	isMarkdown bool
}

var documentClass = sync.OnceValue(func() id {
	return defineClass("GKDocument", "NSScrollView", []string{"NSTextViewDelegate"},
		method{"gkAccessibleElement", "o:", func(self id) uintptr {
			return uintptr(boundObject(self).(*document).text)
		}},
		method{"textDidChange:", "v:o", func(self id, _ uintptr) {
			sendFromView(self, component.TextChangeEvent{})
		}},
		method{"textView:clickedOnLink:atIndex:", "b:ooo", func(self id, _, link, _ uintptr) bool {
			address := nsString{nsObject{id(sendO(id(link), selector("description")))}}
			if (nsObject{id(link)}).isKindOfClass(classNamed("NSURL")) {
				address = nsURL{nsObject{id(link)}}.absoluteString()
			}
			view := owningView(self)
			return view != nil && component.Ask(view.receiver, component.LinkRequest{URL: address.goString()})
		}},
	)
})

// documentOf returns the state of a document view, or nil.
func documentOf(view *nativeView) *document {
	state, _ := boundObject(view.object).(*document)
	return state
}

// NewDocument makes a text view for rich text, or for Markdown that the user
// cannot edit.
func (win *nativeWindow) NewDocument(isEditable, isMarkdown bool) component.NativeView {
	defer autoreleasePool()()
	const nsViewWidthSizable = 2
	scroll := newView(documentClass(), makeRect(0, 0, 320, 200))
	border := nsBezelBorder
	if isMarkdown {
		border = nsNoBorder
	}
	configureScrollView(scroll, border)
	sendVO(scroll.id, selector("setDrawsBackground:"), boolArgument(!isMarkdown))
	text := newView(classNamed("NSTextView"), makeRect(0, 0, 320, 200))
	text.autorelease()
	sendVO(text.id, selector("setRichText:"), 1)
	sendVO(text.id, selector("setEditable:"), boolArgument(isEditable))
	sendVO(text.id, selector("setSelectable:"), 1)
	sendVO(text.id, selector("setVerticallyResizable:"), 1)
	sendVO(text.id, selector("setHorizontallyResizable:"), 0)
	text.setAutoresizingMask(nsViewWidthSizable)
	sendVO(id(sendO(text.id, selector("textContainer"))), selector("setWidthTracksTextView:"), 1)
	sendVS(text.id, selector("setTextContainerInset:"), nsSize{width: 4, height: 6})
	sendVO(text.id, selector("setDrawsBackground:"), boolArgument(!isMarkdown))
	sendVO(text.id, selector("setDelegate:"), uintptr(scroll.id))
	sendVO(text.id, selector("setAllowsUndo:"), 1)
	bindObject(scroll.id, &document{text: text.id, isMarkdown: isMarkdown})
	sendVO(scroll.id, selector("setDocumentView:"), uintptr(text.id))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) DocumentText() string {
	state := documentOf(view)
	if state == nil {
		return ""
	}
	return nsString{nsObject{id(sendO(state.text, selector("string")))}}.goString()
}

func (view *nativeView) SetDocumentText(text string) {
	defer autoreleasePool()()
	if state := documentOf(view); state != nil {
		sendVO(state.text, selector("setString:"), uintptr(newString(text).id))
	}
}

func (view *nativeView) SetDocumentEditable(isEditable bool) {
	if state := documentOf(view); state != nil {
		sendVO(state.text, selector("setEditable:"), boolArgument(isEditable))
	}
}

func (view *nativeView) IsDocumentEditable() bool {
	state := documentOf(view)
	return state != nil && sendB(state.text, selector("isEditable"))
}

// DocumentRTF returns the text and its styles as an RTF document.
func (view *nativeView) DocumentRTF() []byte {
	defer autoreleasePool()()
	state := documentOf(view)
	if state == nil {
		return nil
	}
	length := nsString{nsObject{id(sendO(state.text, selector("string")))}}.length()
	data := nsData{nsObject{id(sendON(state.text, selector("RTFFromRange:"), nsRange{length: uint(length)}))}}
	return data.goBytes()
}

// SetDocumentRTF replaces the text with an RTF document. It reports false for
// data that AppKit cannot read.
func (view *nativeView) SetDocumentRTF(data []byte) bool {
	defer autoreleasePool()()
	state := documentOf(view)
	if state == nil {
		return false
	}
	text := id(sendO(classNamed("NSAttributedString"), selector("alloc")))
	text = id(sendOOO(text, selector("initWithRTF:documentAttributes:"), uintptr(newData(data).id), 0))
	if text == 0 {
		return false
	}
	(nsObject{text}).autorelease()
	sendVO(id(sendO(state.text, selector("textStorage"))), selector("setAttributedString:"), uintptr(text))
	return true
}

// SetMarkdown replaces the text with rendered Markdown. It reports false for a
// source that AppKit cannot read.
func (view *nativeView) SetMarkdown(source string) bool {
	defer autoreleasePool()()
	state := documentOf(view)
	if state == nil {
		return false
	}
	const (
		interpretedSyntaxFull                = 0
		failureReturnPartiallyParsedPossible = 1
	)
	options := newObject(classNamed("NSAttributedStringMarkdownParsingOptions"))
	(nsObject{options}).autorelease()
	sendVO(options, selector("setInterpretedSyntax:"), interpretedSyntaxFull)
	sendVO(options, selector("setFailurePolicy:"), failureReturnPartiallyParsedPossible)
	parsed := id(sendO(classNamed("NSAttributedString"), selector("alloc")))
	parsed = id(sendOOOOO(parsed, selector("initWithMarkdownString:options:baseURL:error:"),
		uintptr(newString(source).id), uintptr(options), 0, 0))
	if parsed == 0 {
		return false
	}
	(nsObject{parsed}).autorelease()
	styled := styleMarkdown(parsed)
	sendVO(id(sendO(state.text, selector("textStorage"))), selector("setAttributedString:"), uintptr(styled))
	return true
}

// The kinds of NSPresentationIntent and the bits of
// NSInlinePresentationIntent that styleMarkdown shows.
const (
	presentationIntentHeader     = 1
	presentationIntentCodeBlock  = 5
	presentationIntentBlockQuote = 6

	inlineEmphasized         = 1 << 0
	inlineStronglyEmphasized = 1 << 1
	inlineCode               = 1 << 2
	inlineStrikethrough      = 1 << 5
)

// attributeRuns calls run for each range of a string where an attribute has
// one value, which can be nil.
func attributeRuns(text id, name nsString, run func(value id, location, length uint)) {
	total := uint(sendO(text, selector("length")))
	for location := uint(0); location < total; {
		var effective nsRange
		value := id(sendOOOU(text, selector("attribute:atIndex:effectiveRange:"), uintptr(name.id),
			uintptr(location), unsafe.Pointer(&effective)))
		run(value, effective.location, effective.length)
		location = max(location+1, effective.location+effective.length)
	}
}

// addAttribute adds an attribute to a range of a mutable attributed string.
func addAttribute(text id, name nsString, value id, location, length uint) {
	sendVOON(text, selector("addAttribute:value:range:"), uintptr(name.id), uintptr(value),
		nsRange{location: location, length: length})
}

// styleMarkdown returns an autoreleased copy of parsed Markdown with fonts for
// headings, code and quotes, which Foundation records as presentation
// intents but does not style, and line breaks between blocks.
func styleMarkdown(source id) id {
	result := id(sendO(source, selector("mutableCopy")))
	(nsObject{result}).autorelease()
	length := uint(sendO(result, selector("length")))
	fontKey, colorKey := constantString("NSFontAttributeName"), constantString("NSForegroundColorAttributeName")
	emptyOptions := uintptr(newDictionary(nil, nil).id)
	textStyleFont := func(style string) id {
		return id(sendOOO(classNamed("NSFont"), selector("preferredFontForTextStyle:options:"),
			uintptr(constantString(style).id), emptyOptions))
	}
	monospaced := func(size float64) id {
		return id(sendODD(classNamed("NSFont"), selector("monospacedSystemFontOfSize:weight:"), size,
			symbolFloat("NSFontWeightRegular")))
	}
	addAttribute(result, fontKey, textStyleFont("NSFontTextStyleBody"), 0, length)
	addAttribute(result, colorKey, namedColor("labelColor").id, 0, length)

	intentKey := constantString("NSPresentationIntentAttributeName")
	attributeRuns(source, intentKey, func(intent id, location, runLength uint) {
		var font id
		isQuote := false
		for current := intent; current != 0; current = id(sendO(current, selector("parentIntent"))) {
			switch sendO(current, selector("intentKind")) {
			case presentationIntentHeader:
				if font == 0 {
					styles := []string{"NSFontTextStyleLargeTitle", "NSFontTextStyleTitle1", "NSFontTextStyleTitle2",
						"NSFontTextStyleHeadline"}
					level := min(max(int(sendO(current, selector("headerLevel"))), 1), 4)
					font = textStyleFont(styles[level-1])
				}
			case presentationIntentCodeBlock:
				if font == 0 {
					font = monospaced(systemFontSize())
				}
			case presentationIntentBlockQuote:
				isQuote = true
			}
		}
		if font != 0 {
			addAttribute(result, fontKey, font, location, runLength)
		}
		if isQuote {
			addAttribute(result, colorKey, namedColor("secondaryLabelColor").id, location, runLength)
		}
	})

	manager := sharedFontManager()
	attributeRuns(source, constantString("NSInlinePresentationIntentAttributeName"),
		func(value id, location, runLength uint) {
			if value == 0 {
				return
			}
			intent := uint(sendO(value, selector("unsignedIntegerValue")))
			font := id(sendOOOU(result, selector("attribute:atIndex:effectiveRange:"), uintptr(fontKey.id),
				uintptr(location), nil))
			if intent&inlineCode != 0 {
				font = monospaced(sendD(font, selector("pointSize")))
			}
			const nsBoldFontMask, nsItalicFontMask = 2, 1
			if intent&inlineStronglyEmphasized != 0 {
				font = id(sendOOO(manager, selector("convertFont:toHaveTrait:"), uintptr(font), nsBoldFontMask))
			}
			if intent&inlineEmphasized != 0 {
				font = id(sendOOO(manager, selector("convertFont:toHaveTrait:"), uintptr(font), nsItalicFontMask))
			}
			if font != 0 {
				addAttribute(result, fontKey, font, location, runLength)
			}
			if intent&inlineStrikethrough != 0 {
				const nsUnderlineStyleSingle = 1
				addAttribute(result, constantString("NSStrikethroughStyleAttributeName"),
					numberWithInteger(nsUnderlineStyleSingle).id, location, runLength)
			}
		})

	// The parser runs blocks together; a line break separates them.
	var breaks []uint
	lastIdentity := -1
	attributeRuns(source, intentKey, func(intent id, location, _ uint) {
		identity := -1
		if intent != 0 {
			identity = int(sendO(intent, selector("identity")))
		}
		if lastIdentity != -1 && identity != lastIdentity && location > 0 {
			breaks = append(breaks, location)
		}
		lastIdentity = identity
	})
	newline := newAttributedString("\n", newDictionary(nil, nil))
	for i := len(breaks) - 1; i >= 0; i-- {
		sendVOO(result, selector("insertAttributedString:atIndex:"), uintptr(newline.id), uintptr(breaks[i]))
	}
	return result
}

// ---- Vector images ----

var vectorViewClass = sync.OnceValue(func() id {
	return defineClass("GKVectorView", "NSImageView", nil,
		method{"fittingSize", "s:", func(self id) nsSize {
			if image := (nsImageView{nsControl{nsView{nsResponder{nsObject{self}}}}}).image(); !image.isNil() {
				return image.size()
			}
			return nsSize{}
		}},
	)
})

func (win *nativeWindow) NewVectorImage() component.NativeView {
	return componentView(win.adoptNewView(newImageViewOf(vectorViewClass()).nsView))
}

// SetVectorImage shows an SVG image and returns its size. ok is false when
// AppKit cannot decode the image.
func (view *nativeView) SetVectorImage(source []byte, label string) (width, height float64, ok bool) {
	if len(source) == 0 {
		return 0, 0, false
	}
	defer autoreleasePool()()
	object := id(sendO(classNamed("NSImage"), selector("alloc")))
	image := nsImage{nsObject{id(sendOO(object, selector("initWithData:"), uintptr(newData(source).id)))}}
	if image.isNil() {
		return 0, 0, false
	}
	image.autorelease()
	imageView := nsImageView{nsControl{nsView{nsResponder{nsObject{view.object}}}}}
	imageView.setImage(image)
	setImageLabel(imageView.nsView, label)
	size := image.size()
	return size.width, size.height, true
}

// ---- Animated images ----

// animation is the state of GKAnimationView: its frames, how long each one
// shows, and the timer that shows the next.
type animation struct {
	view      nsImageView
	frames    []nsImage
	durations []float64
	index     int
	repeats   bool
	timer     nsTimer
}

// schedule shows the next frame after the duration of the frame that shows.
func (state *animation) schedule() {
	state.pause()
	if len(state.frames) == 0 {
		return
	}
	state.timer = scheduleTimer(state.durations[state.index], state.advance)
}

// advance shows the next frame, or stops after the last one when the
// animation does not repeat.
func (state *animation) advance() {
	next := state.index + 1
	if next >= len(state.frames) {
		if !state.repeats {
			state.pause()
			return
		}
		next = 0
	}
	state.index = next
	state.view.setImage(state.frames[next])
	state.schedule()
}

func (state *animation) play() {
	if state.timer.isNil() || !state.timer.isValid() {
		state.schedule()
	}
}

func (state *animation) pause() {
	if !state.timer.isNil() {
		state.timer.invalidate()
		state.timer.release()
		state.timer = nsTimer{}
	}
}

var animationViewClass = sync.OnceValue(func() id {
	return defineClass("GKAnimationView", "NSImageView", nil,
		method{"fittingSize", "s:", func(self id) nsSize {
			if state := boundObject(self).(*animation); len(state.frames) > 0 {
				return state.frames[0].size()
			}
			return nsSize{}
		}},
		method{"viewWillMoveToWindow:", "v:o", func(self id, window uintptr) {
			if window == 0 {
				boundObject(self).(*animation).pause()
			}
			superSendVO(self, classNamed("NSImageView"), selector("viewWillMoveToWindow:"), window)
		}},
		method{"dealloc", "v:", func(self id) {
			if state, ok := boundObject(self).(*animation); ok {
				state.pause()
				for _, frame := range state.frames {
					frame.release()
				}
			}
			unbindObject(self)
			superSendV(self, classNamed("NSImageView"), selector("dealloc"))
		}},
	)
})

func (win *nativeWindow) NewAnimatedImage(frames []ui.AnimationFrame, repeats bool) component.NativeView {
	defer autoreleasePool()()
	view := newImageViewOf(animationViewClass())
	state := &animation{view: view, repeats: repeats}
	for _, frame := range frames {
		image := iconImage(ui.IconSource{Image: frame.Image}, 0)
		if image.isNil() {
			continue
		}
		state.frames = append(state.frames, image)
		state.durations = append(state.durations, frame.Duration.Seconds())
	}
	bindObject(view.id, state)
	if len(state.frames) > 0 {
		view.setImage(state.frames[0])
	}
	view.setAccessibilityRole("NSAccessibilityImageRole")
	return componentView(win.adoptNewView(view.nsView))
}

func (view *nativeView) PlayAnimation(plays bool) {
	state, ok := boundObject(view.object).(*animation)
	if !ok {
		return
	}
	if plays {
		state.play()
	} else {
		state.pause()
	}
}

func (view *nativeView) IsAnimationPlaying() bool {
	state, ok := boundObject(view.object).(*animation)
	return ok && !state.timer.isNil() && state.timer.isValid()
}

// ---- Video ----

// cmTimeSeconds returns a time in seconds, or 0 for a time that is not a
// finite number.
func cmTimeSeconds(t cmTime) float64 {
	const valid, indefinite, infinite = 1, 16, 4 | 8
	if t.flags&valid == 0 || t.flags&(indefinite|infinite) != 0 || t.timescale == 0 {
		return 0
	}
	seconds := float64(t.value) / float64(t.timescale)
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0
	}
	return seconds
}

// cmTimeWithSeconds returns the time of a number of seconds in a timescale.
func cmTimeWithSeconds(seconds float64, timescale int32) cmTime {
	const valid = 1
	return cmTime{value: int64(math.Round(seconds * float64(timescale))), timescale: timescale, flags: valid}
}

// player returns the AVPlayer of a video view.
func (view *nativeView) player() id {
	return id(sendO(view.object, selector("player")))
}

// NewVideo makes an AVPlayerView for a URL or a file path. It returns nil
// for a source that is not a URL.
func (win *nativeWindow) NewVideo(source string, showsControls, autoplays, isMuted bool) component.NativeView {
	defer autoreleasePool()()
	var url nsURL
	if strings.Contains(source, "://") {
		url = urlWithString(source)
	} else {
		standardized := id(sendO(newString(source).id, selector("stringByStandardizingPath")))
		url = nsURL{nsObject{id(sendOO(classNamed("NSURL"), selector("fileURLWithPath:"), uintptr(standardized)))}}
	}
	if url.isNil() {
		return nil
	}
	const (
		avPlayerViewControlsStyleNone   = 0
		avPlayerViewControlsStyleInline = 1
	)
	view := newView(classNamed("AVPlayerView"), makeRect(0, 0, 320, 180))
	player := id(sendOO(classNamed("AVPlayer"), selector("playerWithURL:"), uintptr(url.id)))
	sendVO(view.id, selector("setPlayer:"), uintptr(player))
	sendVO(player, selector("setMuted:"), boolArgument(isMuted))
	style := avPlayerViewControlsStyleNone
	if showsControls {
		style = avPlayerViewControlsStyleInline
	}
	sendVO(view.id, selector("setControlsStyle:"), uintptr(style))
	if autoplays {
		sendV(player, selector("play"))
	}
	return componentView(win.adoptNewView(view))
}

func (view *nativeView) PlayVideo(plays bool) {
	if plays {
		sendV(view.player(), selector("play"))
	} else {
		sendV(view.player(), selector("pause"))
	}
}

func (view *nativeView) IsVideoPlaying() bool {
	return sendF(view.player(), selector("rate")) != 0
}

// VideoPosition returns the position in seconds.
func (view *nativeView) VideoPosition() float64 {
	return cmTimeSeconds(sendT(view.player(), selector("currentTime")))
}

func (view *nativeView) VideoDuration() float64 {
	item := id(sendO(view.player(), selector("currentItem")))
	if item == 0 {
		return 0
	}
	return cmTimeSeconds(sendT(item, selector("duration")))
}

func (view *nativeView) SeekVideo(seconds float64) {
	zero := cmTime{timescale: 1, flags: 1}
	sendVTTT(view.player(), selector("seekToTime:toleranceBefore:toleranceAfter:"), cmTimeWithSeconds(seconds, 600),
		zero, zero)
}

func (view *nativeView) ReleaseVideo() {
	sendV(view.player(), selector("pause"))
	sendVO(view.object, selector("setPlayer:"), 0)
}

// ---- Web view ----

// NewWebView makes a WKWebView. scripts lets the pages run JavaScript.
func (win *nativeWindow) NewWebView(allowsScripts bool) component.NativeView {
	defer autoreleasePool()()
	configuration := newObject(classNamed("WKWebViewConfiguration"))
	(nsObject{configuration}).autorelease()
	preferences := id(sendO(configuration, selector("defaultWebpagePreferences")))
	sendVO(preferences, selector("setAllowsContentJavaScript:"), boolArgument(allowsScripts))
	object := id(sendO(classNamed("WKWebView"), selector("alloc")))
	object = id(sendORO(object, selector("initWithFrame:configuration:"), makeRect(0, 0, 320, 240),
		uintptr(configuration)))
	return componentView(win.adoptNewView(nsView{nsResponder{nsObject{object}}}))
}

// LoadURL loads an address. It reports false for an address that is not a
// URL.
func (view *nativeView) LoadURL(address string) bool {
	defer autoreleasePool()()
	url := urlWithString(address)
	if url.isNil() || id(sendO(url.id, selector("scheme"))) == 0 {
		return false
	}
	request := sendOO(classNamed("NSURLRequest"), selector("requestWithURL:"), uintptr(url.id))
	sendOO(view.object, selector("loadRequest:"), request)
	return true
}

func (view *nativeView) LoadHTML(html string) {
	defer autoreleasePool()()
	sendOOO(view.object, selector("loadHTMLString:baseURL:"), uintptr(newString(html).id), 0)
}

func (view *nativeView) WebViewURL() string {
	url := nsURL{nsObject{id(sendO(view.object, selector("URL")))}}
	if url.isNil() {
		return ""
	}
	return url.absoluteString().goString()
}

func (view *nativeView) ReleaseWebView() {
	sendV(view.object, selector("stopLoading"))
}
