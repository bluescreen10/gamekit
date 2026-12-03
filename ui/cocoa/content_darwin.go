//go:build darwin && cgo

package cocoa

import (
	"math"
	"strings"
	"sync"
	"unsafe"

	"github.com/bluescreen10/gamekit/internal/objc"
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
	objc.SendVO(view.id, selSetImageScaling, nsImageScaleProportionallyUpOrDown)
	return view
}

// setImageLabel names an image for assistive technologies. An image without
// a name is not an element.
func setImageLabel(view nsView, label string) {
	objc.SendVO(view.id, selSetAccessibilityElement, boolArgument(label != ""))
	var text uintptr
	if label != "" {
		text = uintptr(newString(label).id)
	}
	objc.SendVO(view.id, selSetAccessibilityLabel, text)
	view.setAccessibilityRole("NSAccessibilityImageRole")
}

// ---- Icon ----

// iconView is the state of GKIconView: the size that the icon prefers.
type iconView struct {
	preferred nsSize
}

var iconViewClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKIconView", "NSImageView", nil,
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			if state, ok := objc.Bound(self).(*iconView); ok && state.preferred.Width > 0 {
				return state.preferred
			}
			if image := (nsImageView{nsControl{nsView{nsResponder{nsObject{self}}}}}).image(); !image.isNil() {
				return image.size()
			}
			return nsSize{Width: 16, Height: 16}
		}},
	)
})

func (win *nativeWindow) NewIconView() component.NativeView {
	view := newImageViewOf(iconViewClass())
	objc.Bind(view.id, &iconView{})
	return componentView(win.adoptNewView(view.nsView))
}

// SetIcon shows an image at a size, with a semantic color and a name for
// assistive technologies.
func (view *nativeView) SetIcon(source ui.IconSource, width, height, tint int, name string) {
	defer objc.AutoreleasePool()()
	icon := nsImageView{nsControl{nsView{nsResponder{nsObject{view.object}}}}}
	image := iconImage(source, float64(max(width, height)))
	if !image.isNil() {
		image.autorelease()
	}
	icon.setImage(image)
	if state, ok := objc.Bound(icon.id).(*iconView); ok {
		state.preferred = nsSize{Width: float64(width), Height: float64(height)}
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
	return objc.DefineClass("GKDocument", "NSScrollView", []string{"NSTextViewDelegate"},
		objc.Method{Selector: "gkAccessibleElement", Shape: "o:", Function: func(self id) uintptr {
			return uintptr(objc.Bound(self).(*document).text)
		}},
		objc.Method{Selector: "textDidChange:", Shape: "v:o", Function: func(self id, _ uintptr) {
			sendFromView(self, component.TextChangeEvent{})
		}},
		objc.Method{Selector: "textView:clickedOnLink:atIndex:", Shape: "b:ooo", Function: func(self id, _, link, _ uintptr) bool {
			address := nsString{nsObject{id(objc.SendO(id(link), selDescription))}}
			if (nsObject{id(link)}).isKindOfClass(classNSURL) {
				address = nsURL{nsObject{id(link)}}.absoluteString()
			}
			view := owningView(self)
			return view != nil && component.Ask(view.receiver, component.LinkRequest{URL: address.goString()})
		}},
	)
})

// documentOf returns the state of a document view, or nil.
func documentOf(view *nativeView) *document {
	state, _ := objc.Bound(view.object).(*document)
	return state
}

// NewDocument makes a text view for rich text, or for Markdown that the user
// cannot edit.
func (win *nativeWindow) NewDocument(isEditable, isMarkdown bool) component.NativeView {
	defer objc.AutoreleasePool()()
	const nsViewWidthSizable = 2
	scroll := newView(documentClass(), objc.MakeRect(0, 0, 320, 200))
	border := nsBezelBorder
	if isMarkdown {
		border = nsNoBorder
	}
	configureScrollView(scroll, border)
	objc.SendVO(scroll.id, selSetDrawsBackground, boolArgument(!isMarkdown))
	text := newView(classNSTextView, objc.MakeRect(0, 0, 320, 200))
	text.autorelease()
	objc.SendVO(text.id, selSetRichText, 1)
	objc.SendVO(text.id, selSetEditable, boolArgument(isEditable))
	objc.SendVO(text.id, selSetSelectable, 1)
	objc.SendVO(text.id, selSetVerticallyResizable, 1)
	objc.SendVO(text.id, selSetHorizontallyResizable, 0)
	text.setAutoresizingMask(nsViewWidthSizable)
	objc.SendVO(id(objc.SendO(text.id, selTextContainer)), selSetWidthTracksTextView, 1)
	objc.SendVS(text.id, selSetTextContainerInset, nsSize{Width: 4, Height: 6})
	objc.SendVO(text.id, selSetDrawsBackground, boolArgument(!isMarkdown))
	objc.SendVO(text.id, selSetDelegate, uintptr(scroll.id))
	objc.SendVO(text.id, selSetAllowsUndo, 1)
	objc.Bind(scroll.id, &document{text: text.id, isMarkdown: isMarkdown})
	objc.SendVO(scroll.id, selSetDocumentView, uintptr(text.id))
	return componentView(win.adoptNewView(scroll))
}

func (view *nativeView) DocumentText() string {
	state := documentOf(view)
	if state == nil {
		return ""
	}
	return nsString{nsObject{id(objc.SendO(state.text, selString))}}.goString()
}

func (view *nativeView) SetDocumentText(text string) {
	defer objc.AutoreleasePool()()
	if state := documentOf(view); state != nil {
		objc.SendVO(state.text, selSetString, uintptr(newString(text).id))
	}
}

func (view *nativeView) SetDocumentEditable(isEditable bool) {
	if state := documentOf(view); state != nil {
		objc.SendVO(state.text, selSetEditable, boolArgument(isEditable))
	}
}

func (view *nativeView) IsDocumentEditable() bool {
	state := documentOf(view)
	return state != nil && objc.SendB(state.text, selIsEditable)
}

// DocumentRTF returns the text and its styles as an RTF document.
func (view *nativeView) DocumentRTF() []byte {
	defer objc.AutoreleasePool()()
	state := documentOf(view)
	if state == nil {
		return nil
	}
	length := nsString{nsObject{id(objc.SendO(state.text, selString))}}.length()
	data := nsData{nsObject{id(objc.SendON(state.text, selRTFFromRange, nsRange{Length: uint(length)}))}}
	return data.goBytes()
}

// SetDocumentRTF replaces the text with an RTF document. It reports false for
// data that AppKit cannot read.
func (view *nativeView) SetDocumentRTF(data []byte) bool {
	defer objc.AutoreleasePool()()
	state := documentOf(view)
	if state == nil {
		return false
	}
	text := id(objc.SendO(classNSAttributedString, selAlloc))
	text = id(objc.SendOOO(text, selInitWithRTFDocumentAttributes, uintptr(newData(data).id), 0))
	if text == 0 {
		return false
	}
	(nsObject{text}).autorelease()
	objc.SendVO(id(objc.SendO(state.text, selTextStorage)), selSetAttributedString, uintptr(text))
	return true
}

// SetMarkdown replaces the text with rendered Markdown. It reports false for a
// source that AppKit cannot read.
func (view *nativeView) SetMarkdown(source string) bool {
	defer objc.AutoreleasePool()()
	state := documentOf(view)
	if state == nil {
		return false
	}
	const (
		interpretedSyntaxFull                = 0
		failureReturnPartiallyParsedPossible = 1
	)
	options := newObject(classNSAttributedStringMarkdownParsingOptions)
	(nsObject{options}).autorelease()
	objc.SendVO(options, selSetInterpretedSyntax, interpretedSyntaxFull)
	objc.SendVO(options, selSetFailurePolicy, failureReturnPartiallyParsedPossible)
	parsed := id(objc.SendO(classNSAttributedString, selAlloc))
	parsed = id(objc.SendOOOOO(parsed, selInitWithMarkdownStringOptionsBaseURLError,
		uintptr(newString(source).id), uintptr(options), 0, 0))
	if parsed == 0 {
		return false
	}
	(nsObject{parsed}).autorelease()
	styled := styleMarkdown(parsed)
	objc.SendVO(id(objc.SendO(state.text, selTextStorage)), selSetAttributedString, uintptr(styled))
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
	total := uint(objc.SendO(text, selLength))
	for location := uint(0); location < total; {
		var effective nsRange
		value := id(objc.SendOOOU(text, selAttributeAtIndexEffectiveRange, uintptr(name.id),
			uintptr(location), unsafe.Pointer(&effective)))
		run(value, effective.Location, effective.Length)
		location = max(location+1, effective.Location+effective.Length)
	}
}

// addAttribute adds an attribute to a range of a mutable attributed string.
func addAttribute(text id, name nsString, value id, location, length uint) {
	objc.SendVOON(text, selAddAttributeValueRange, uintptr(name.id), uintptr(value),
		nsRange{Location: location, Length: length})
}

// styleMarkdown returns an autoreleased copy of parsed Markdown with fonts for
// headings, code and quotes, and with line breaks between blocks. Foundation
// records these as presentation intents but does not style them.
func styleMarkdown(source id) id {
	result := id(objc.SendO(source, selMutableCopy))
	(nsObject{result}).autorelease()
	length := uint(objc.SendO(result, selLength))
	fontKey, colorKey := constantString("NSFontAttributeName"), constantString("NSForegroundColorAttributeName")
	emptyOptions := uintptr(newDictionary(nil, nil).id)
	textStyleFont := func(style string) id {
		return id(objc.SendOOO(classNSFont, selPreferredFontForTextStyleOptions,
			uintptr(constantString(style).id), emptyOptions))
	}
	monospaced := func(size float64) id {
		return id(objc.SendODD(classNSFont, selMonospacedSystemFontOfSizeWeight, size,
			objc.SymbolFloat("NSFontWeightRegular")))
	}
	addAttribute(result, fontKey, textStyleFont("NSFontTextStyleBody"), 0, length)
	addAttribute(result, colorKey, namedColor("labelColor").id, 0, length)

	intentKey := constantString("NSPresentationIntentAttributeName")
	attributeRuns(source, intentKey, func(intent id, location, runLength uint) {
		var font id
		isQuote := false
		for current := intent; current != 0; current = id(objc.SendO(current, selParentIntent)) {
			switch objc.SendO(current, selIntentKind) {
			case presentationIntentHeader:
				if font == 0 {
					styles := []string{"NSFontTextStyleLargeTitle", "NSFontTextStyleTitle1", "NSFontTextStyleTitle2",
						"NSFontTextStyleHeadline"}
					level := min(max(int(objc.SendO(current, selHeaderLevel)), 1), 4)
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
			intent := uint(objc.SendO(value, selUnsignedIntegerValue))
			font := id(objc.SendOOOU(result, selAttributeAtIndexEffectiveRange, uintptr(fontKey.id),
				uintptr(location), nil))
			if intent&inlineCode != 0 {
				font = monospaced(objc.SendD(font, selPointSize))
			}
			const nsBoldFontMask, nsItalicFontMask = 2, 1
			if intent&inlineStronglyEmphasized != 0 {
				font = id(objc.SendOOO(manager, selConvertFontToHaveTrait, uintptr(font), nsBoldFontMask))
			}
			if intent&inlineEmphasized != 0 {
				font = id(objc.SendOOO(manager, selConvertFontToHaveTrait, uintptr(font), nsItalicFontMask))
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
			identity = int(objc.SendO(intent, selIdentity))
		}
		if lastIdentity != -1 && identity != lastIdentity && location > 0 {
			breaks = append(breaks, location)
		}
		lastIdentity = identity
	})
	newline := newAttributedString("\n", newDictionary(nil, nil))
	for i := len(breaks) - 1; i >= 0; i-- {
		objc.SendVOO(result, selInsertAttributedStringAtIndex, uintptr(newline.id), uintptr(breaks[i]))
	}
	return result
}

// ---- Vector images ----

var vectorViewClass = sync.OnceValue(func() id {
	return objc.DefineClass("GKVectorView", "NSImageView", nil,
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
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
	defer objc.AutoreleasePool()()
	object := id(objc.SendO(classNSImage, selAlloc))
	image := nsImage{nsObject{id(objc.SendOO(object, selInitWithData, uintptr(newData(source).id)))}}
	if image.isNil() {
		return 0, 0, false
	}
	image.autorelease()
	imageView := nsImageView{nsControl{nsView{nsResponder{nsObject{view.object}}}}}
	imageView.setImage(image)
	setImageLabel(imageView.nsView, label)
	size := image.size()
	return size.Width, size.Height, true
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
	return objc.DefineClass("GKAnimationView", "NSImageView", nil,
		objc.Method{Selector: "fittingSize", Shape: "s:", Function: func(self id) nsSize {
			if state := objc.Bound(self).(*animation); len(state.frames) > 0 {
				return state.frames[0].size()
			}
			return nsSize{}
		}},
		objc.Method{Selector: "viewWillMoveToWindow:", Shape: "v:o", Function: func(self id, window uintptr) {
			if window == 0 {
				objc.Bound(self).(*animation).pause()
			}
			objc.SuperSendVO(self, classNSImageView, selViewWillMoveToWindow, window)
		}},
		objc.Method{Selector: "dealloc", Shape: "v:", Function: func(self id) {
			if state, ok := objc.Bound(self).(*animation); ok {
				state.pause()
				for _, frame := range state.frames {
					frame.release()
				}
			}
			objc.Unbind(self)
			objc.SuperSendV(self, classNSImageView, selDealloc)
		}},
	)
})

func (win *nativeWindow) NewAnimatedImage(frames []ui.AnimationFrame, repeats bool) component.NativeView {
	defer objc.AutoreleasePool()()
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
	objc.Bind(view.id, state)
	if len(state.frames) > 0 {
		view.setImage(state.frames[0])
	}
	view.setAccessibilityRole("NSAccessibilityImageRole")
	return componentView(win.adoptNewView(view.nsView))
}

func (view *nativeView) PlayAnimation(plays bool) {
	state, ok := objc.Bound(view.object).(*animation)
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
	state, ok := objc.Bound(view.object).(*animation)
	return ok && !state.timer.isNil() && state.timer.isValid()
}

// ---- Video ----

// cmTimeSeconds returns a time in seconds, or 0 for a time that is not a
// finite number.
func cmTimeSeconds(t cmTime) float64 {
	const valid, indefinite, infinite = 1, 16, 4 | 8
	if t.Flags&valid == 0 || t.Flags&(indefinite|infinite) != 0 || t.Timescale == 0 {
		return 0
	}
	seconds := float64(t.Value) / float64(t.Timescale)
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return 0
	}
	return seconds
}

// cmTimeWithSeconds returns the time of a number of seconds in a timescale.
func cmTimeWithSeconds(seconds float64, timescale int32) cmTime {
	const valid = 1
	return cmTime{Value: int64(math.Round(seconds * float64(timescale))), Timescale: timescale, Flags: valid}
}

// player returns the AVPlayer of a video view.
func (view *nativeView) player() id {
	return id(objc.SendO(view.object, selPlayer))
}

// NewVideo makes an AVPlayerView for a URL or a file path. It returns nil
// for a source that is not a URL.
func (win *nativeWindow) NewVideo(source string, showsControls, autoplays, isMuted bool) component.NativeView {
	defer objc.AutoreleasePool()()
	var url nsURL
	if strings.Contains(source, "://") {
		url = urlWithString(source)
	} else {
		standardized := id(objc.SendO(newString(source).id, selStringByStandardizingPath))
		url = nsURL{nsObject{id(objc.SendOO(classNSURL, selFileURLWithPath, uintptr(standardized)))}}
	}
	if url.isNil() {
		return nil
	}
	const (
		avPlayerViewControlsStyleNone   = 0
		avPlayerViewControlsStyleInline = 1
	)
	view := newView(classAVPlayerView, objc.MakeRect(0, 0, 320, 180))
	player := id(objc.SendOO(classAVPlayer, selPlayerWithURL, uintptr(url.id)))
	objc.SendVO(view.id, selSetPlayer, uintptr(player))
	objc.SendVO(player, selSetMuted, boolArgument(isMuted))
	style := avPlayerViewControlsStyleNone
	if showsControls {
		style = avPlayerViewControlsStyleInline
	}
	objc.SendVO(view.id, selSetControlsStyle, uintptr(style))
	if autoplays {
		objc.SendV(player, selPlay)
	}
	return componentView(win.adoptNewView(view))
}

func (view *nativeView) PlayVideo(plays bool) {
	if plays {
		objc.SendV(view.player(), selPlay)
	} else {
		objc.SendV(view.player(), selPause)
	}
}

func (view *nativeView) IsVideoPlaying() bool {
	return objc.SendF(view.player(), selRate) != 0
}

// VideoPosition returns the position in seconds.
func (view *nativeView) VideoPosition() float64 {
	return cmTimeSeconds(objc.SendT(view.player(), selCurrentTime))
}

func (view *nativeView) VideoDuration() float64 {
	item := id(objc.SendO(view.player(), selCurrentItem))
	if item == 0 {
		return 0
	}
	return cmTimeSeconds(objc.SendT(item, selDuration))
}

func (view *nativeView) SeekVideo(seconds float64) {
	zero := cmTime{Timescale: 1, Flags: 1}
	objc.SendVTTT(view.player(), selSeekToTimeToleranceBeforeToleranceAfter, cmTimeWithSeconds(seconds, 600),
		zero, zero)
}

func (view *nativeView) ReleaseVideo() {
	objc.SendV(view.player(), selPause)
	objc.SendVO(view.object, selSetPlayer, 0)
}

// ---- Web view ----

// NewWebView makes a WKWebView. scripts lets the pages run JavaScript.
func (win *nativeWindow) NewWebView(allowsScripts bool) component.NativeView {
	defer objc.AutoreleasePool()()
	configuration := newObject(classWKWebViewConfiguration)
	(nsObject{configuration}).autorelease()
	preferences := id(objc.SendO(configuration, selDefaultWebpagePreferences))
	objc.SendVO(preferences, selSetAllowsContentJavaScript, boolArgument(allowsScripts))
	object := id(objc.SendO(classWKWebView, selAlloc))
	object = id(objc.SendORO(object, selInitWithFrameConfiguration, objc.MakeRect(0, 0, 320, 240),
		uintptr(configuration)))
	return componentView(win.adoptNewView(nsView{nsResponder{nsObject{object}}}))
}

// LoadURL loads an address. It reports false for an address that is not a
// URL.
func (view *nativeView) LoadURL(address string) bool {
	defer objc.AutoreleasePool()()
	url := urlWithString(address)
	if url.isNil() || id(objc.SendO(url.id, selScheme)) == 0 {
		return false
	}
	request := objc.SendOO(classNSURLRequest, selRequestWithURL, uintptr(url.id))
	objc.SendOO(view.object, selLoadRequest, request)
	return true
}

func (view *nativeView) LoadHTML(html string) {
	defer objc.AutoreleasePool()()
	objc.SendOOO(view.object, selLoadHTMLStringBaseURL, uintptr(newString(html).id), 0)
}

func (view *nativeView) WebViewURL() string {
	url := nsURL{nsObject{id(objc.SendO(view.object, selURL))}}
	if url.isNil() {
		return ""
	}
	return url.absoluteString().goString()
}

func (view *nativeView) ReleaseWebView() {
	objc.SendV(view.object, selStopLoading)
}
