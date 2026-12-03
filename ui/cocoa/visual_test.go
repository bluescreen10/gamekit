//go:build darwin && cgo

package cocoa_test

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/bluescreen10/gamekit/ui"
	"github.com/bluescreen10/gamekit/ui/cocoa"
)

// The visual tests render widgets and look for what each one must draw. Some
// examples are the disc of a badge, the fill of a range and the line of a
// separator. They check
// shapes and colors, not whole pictures. So they hold across versions of macOS
// and with any accent color. They take the colors that they expect from AppKit,
// in the appearance of the window.
//
// A snapshot renders the layers of the window, which leaves out the Core Image
// filters of layers. An example is the tint of a progress bar in a warning or
// an error state. The tests do not look at those filters.

// snapshotMargin is the margin of points around a widget in a snapshot. The
// widget is at the margin, so its decorations that extend past it, such as
// the badge of a button, are in the snapshot.
const snapshotMargin = 10

// snapshotCase is a widget that a visual test looks at.
type snapshotCase struct {
	name string
	size ui.Size
	make func(window ui.Window) (ui.Widget, error)
}

// redPixels is the source of the image tests: two by one red pixels.
var redPixels = func() image.Image {
	picture := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	for i := 0; i < len(picture.Pix); i += 4 {
		copy(picture.Pix[i:], []byte{255, 0, 0, 255})
	}
	return picture
}()

// imageCase is an image of red pixels, twice as wide as tall, in a square
// view with an alignment.
func imageCase(name string, alignment ui.Anchor) snapshotCase {
	return snapshotCase{name, ui.Size{Width: 40, Height: 40}, func(window ui.Window) (ui.Widget, error) {
		view, err := window.CreateImage(ui.ImageOptions{Source: redPixels, Scaling: ui.ImageScaleFit})
		if err == nil {
			view.SetAlignment(alignment)
		}
		return view, err
	}}
}

func buttonCase(name string, isBusy bool) snapshotCase {
	return snapshotCase{name, ui.Size{Width: 100, Height: 32}, func(window ui.Window) (ui.Widget, error) {
		button, err := window.CreateButton("Inbox")
		if err == nil {
			button.SetBusy(isBusy)
		}
		return button, err
	}}
}

var snapshotCases = []snapshotCase{
	{"button_badge", ui.Size{Width: 100, Height: 32}, func(window ui.Window) (ui.Widget, error) {
		button, err := window.CreateButton("Inbox")
		if err == nil {
			button.SetBadge("3")
		}
		return button, err
	}},
	buttonCase("button", false),
	buttonCase("button_busy", true),
	{"button_styled", ui.Size{Width: 100, Height: 32}, func(window ui.Window) (ui.Widget, error) {
		button, err := window.CreateButton("Go")
		if err == nil {
			err = button.SetStyle(ui.WidgetStyle{BackgroundColor: color.NRGBA{G: 160, B: 80, A: 255},
				ForegroundColor: color.White, CornerRadius: 6})
		}
		return button, err
	}},
	{"badge_error", ui.Size{Width: 24, Height: 18}, func(window ui.Window) (ui.Widget, error) {
		return window.CreateBadge(ui.BadgeOptions{Count: 7, Severity: ui.SeverityError})
	}},
	{"badge_information", ui.Size{Width: 24, Height: 18}, func(window ui.Window) (ui.Widget, error) {
		return window.CreateBadge(ui.BadgeOptions{Count: 7, Severity: ui.SeverityInformation})
	}},
	{"section_badge", ui.Size{Width: 200, Height: 60}, func(window ui.Window) (ui.Widget, error) {
		content, err := window.CreateLabel("Content")
		if err != nil {
			return nil, err
		}
		section, err := window.CreateSection(ui.SectionOptions{Title: "Section", Content: content, Expanded: true})
		if err == nil {
			section.SetBadge("2")
		}
		return section, err
	}},
	{"separator", ui.Size{Width: 200, Height: 20}, func(window ui.Window) (ui.Widget, error) {
		return window.CreateSeparator(ui.Horizontal)
	}},
	{"separator_label", ui.Size{Width: 200, Height: 20}, func(window ui.Window) (ui.Widget, error) {
		separator, err := window.CreateSeparator(ui.Horizontal)
		if err == nil {
			separator.SetLabel("OR")
		}
		return separator, err
	}},
	{"range_slider", ui.Size{Width: 200, Height: 22}, func(window ui.Window) (ui.Widget, error) {
		return window.CreateRangeSlider(ui.RangeSliderOptions{Maximum: 100, LowerValue: 20, UpperValue: 80})
	}},
	{"key_recorder", ui.Size{Width: 140, Height: 24}, func(window ui.Window) (ui.Widget, error) {
		return window.CreateKeyRecorder(ui.KeyRecorderOptions{Shortcut: ui.Shortcut{Key: "K", Command: true}})
	}},
	imageCase("image_center", ui.AnchorCenter),
	imageCase("image_top", ui.AnchorTop),
}

// themes are the themes that the visual tests look at each widget in.
var themes = []struct {
	name  string
	theme ui.Theme
}{{"light", ui.ThemeLight}, {"dark", ui.ThemeDark}}

// visual holds what TestMain renders for the visual tests, which do not run
// on the main thread.
var visual struct {
	err error
	// snapshots are the snapshots by the name of their theme and case, such
	// as dark-badge_error.
	snapshots map[string]*image.NRGBA
	// colors are the colors of AppKit that the tests expect. The key is the
	// name of the theme and the name of the class method of NSColor, such as
	// dark-systemRedColor.
	colors map[string]color.NRGBA
}

// takeSnapshots renders the widgets of the visual tests in a window of their
// own, in each theme. With GAMEKIT_SNAPSHOT_DIR set, it also writes each one
// as a PNG file there, so that a person can look at them.
func takeSnapshots(backend ui.Backend) error {
	window, err := backend.CreateWindow(ui.WindowOptions{
		Title: "visual test", Size: ui.Size{Width: 400, Height: 200}, Hidden: true,
	})
	if err != nil {
		return err
	}
	defer window.Close()
	visual.snapshots = map[string]*image.NRGBA{}
	visual.colors = map[string]color.NRGBA{}
	directory := os.Getenv("GAMEKIT_SNAPSHOT_DIR")
	for _, theme := range themes {
		if err := window.SetTheme(theme.theme); err != nil {
			return err
		}
		for _, name := range []string{"systemRedColor", "systemBlueColor", "systemGrayColor", "controlAccentColor",
			"whiteColor"} {
			visual.colors[theme.name+"-"+name] = cocoa.ResolvedColor(window, name)
		}
		for _, test := range snapshotCases {
			widget, err := test.make(window)
			if err != nil {
				return fmt.Errorf("%s: %w", test.name, err)
			}
			widget.SetBounds(ui.Rect{Position: ui.Point{X: 20, Y: 20}, Size: test.size})
			picture := cocoa.Snapshot(widget, snapshotMargin)
			widget.Close()
			key := theme.name + "-" + test.name
			if picture == nil {
				return fmt.Errorf("%s: no snapshot", key)
			}
			visual.snapshots[key] = picture
			if directory != "" {
				if err := writePNG(filepath.Join(directory, key+".png"), picture); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func writePNG(path string, picture image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, picture)
}

// ---- Looking at pictures ----

// look is a visual test in a theme.
type look struct {
	*testing.T
	theme string
}

// inThemes runs a visual test in each theme, as a subtest named after the
// theme.
func inThemes(t *testing.T, test func(l look)) {
	if visual.err != nil {
		t.Fatal(visual.err)
	}
	for _, theme := range themes {
		t.Run(theme.name, func(t *testing.T) {
			test(look{t, theme.name})
		})
	}
}

// snapshot returns the snapshot of a case in the theme.
func (l look) snapshot(name string) *image.NRGBA {
	l.Helper()
	picture := visual.snapshots[l.theme+"-"+name]
	if picture == nil {
		l.Fatalf("no snapshot %s", name)
	}
	return picture
}

// color returns a color of AppKit in the theme, by the name of its class
// method of NSColor.
func (l look) color(name string) color.NRGBA {
	return visual.colors[l.theme+"-"+name]
}

// fail reports a visual failure and keeps the snapshot where a person can
// look at it.
func (l look) fail(name string, format string, arguments ...any) {
	l.Helper()
	key := l.theme + "-" + name
	path := filepath.Join(os.Getenv("GAMEKIT_SNAPSHOT_DIR"), key+".png")
	if os.Getenv("GAMEKIT_SNAPSHOT_DIR") == "" {
		path = filepath.Join(os.TempDir(), "gamekit-"+key+".png")
		if err := writePNG(path, visual.snapshots[key]); err != nil {
			l.Log(err)
		}
	}
	l.Errorf("%s: %s (snapshot %s)", name, fmt.Sprintf(format, arguments...), path)
}

// frame returns the widget in its snapshot.
func frame(picture *image.NRGBA) image.Rectangle {
	return image.Rect(snapshotMargin, snapshotMargin,
		picture.Bounds().Dx()-snapshotMargin, picture.Bounds().Dy()-snapshotMargin)
}

// matcher reports whether a pixel is of a kind.
type matcher func(c color.NRGBA) bool

// count returns the number of pixels of a region that match.
func count(picture *image.NRGBA, region image.Rectangle, match matcher) int {
	total := 0
	region = region.Intersect(picture.Bounds())
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			if match(picture.NRGBAAt(x, y)) {
				total++
			}
		}
	}
	return total
}

// distance returns how far apart two colors are, as the sum of the
// differences of their channels.
func distance(a, b color.NRGBA) int {
	abs := func(value int) int { return max(value, -value) }
	return abs(int(a.R)-int(b.R)) + abs(int(a.G)-int(b.G)) + abs(int(a.B)-int(b.B))
}

// near matches the opaque pixels of about a color.
func near(want color.NRGBA) matcher {
	return func(c color.NRGBA) bool {
		return c.A > 200 && distance(c, want) <= 60
	}
}

// unlike matches the pixels that stand out from a color: lines, text and
// fills over a background.
func unlike(background color.NRGBA) matcher {
	return func(c color.NRGBA) bool {
		return distance(c, background) > 60
	}
}

// faintlyUnlike matches the pixels that differ at all from a color, such as
// the faint lines of separators.
func faintlyUnlike(background color.NRGBA) matcher {
	return func(c color.NRGBA) bool {
		return distance(c, background) > 12
	}
}

// background returns the color of the window around a widget.
func background(picture *image.NRGBA) color.NRGBA {
	return picture.NRGBAAt(1, 1)
}

// atLeast fails when fewer pixels of a region match than a number.
func (l look) atLeast(name, what string, region image.Rectangle, match matcher, minimum int) {
	l.Helper()
	if got := count(l.snapshot(name), region, match); got < minimum {
		l.fail(name, "%s: %d pixels, want at least %d", what, got, minimum)
	}
}

// atMost fails when more pixels of a region match than a number.
func (l look) atMost(name, what string, region image.Rectangle, match matcher, maximum int) {
	l.Helper()
	if got := count(l.snapshot(name), region, match); got > maximum {
		l.fail(name, "%s: %d pixels, want at most %d", what, got, maximum)
	}
}

// ---- Tests ----

// A badge on a button is a red disc with a white count, over the top
// trailing corner.
func TestVisualButtonBadge(t *testing.T) {
	inThemes(t, func(l look) {
		picture := l.snapshot("button_badge")
		widget := frame(picture)
		corner := image.Rect(widget.Max.X-24, 0, picture.Bounds().Dx(), widget.Min.Y+12)
		l.atLeast("button_badge", "red disc", corner, near(l.color("systemRedColor")), 100)
		l.atLeast("button_badge", "white count", corner, near(l.color("whiteColor")), 6)
	})
}

// A busy button shows a spinner in place of its title.
func TestVisualBusyButton(t *testing.T) {
	inThemes(t, func(l look) {
		idle, busy := l.snapshot("button"), l.snapshot("button_busy")
		title := frame(idle).Inset(8)
		bezel := idle.NRGBAAt(frame(idle).Min.X+6, frame(idle).Min.Y+frame(idle).Dy()/2)
		ink := func(c color.NRGBA) bool { return distance(c, bezel) > 200 }
		idleInk, busyInk := count(idle, title, ink), count(busy, title, ink)
		if idleInk < 30 {
			l.fail("button", "title: %d dark pixels, want at least 30", idleInk)
		}
		if busyInk > idleInk/3 {
			l.fail("button_busy", "title still drawn: %d dark pixels, idle has %d", busyInk, idleInk)
		}
		if count(busy, title, unlike(bezel)) < 20 {
			l.fail("button_busy", "no spinner")
		}
	})
}

// A button with a background color is a flat button filled with it.
func TestVisualStyledButton(t *testing.T) {
	inThemes(t, func(l look) {
		picture := l.snapshot("button_styled")
		widget := frame(picture)
		green := color.NRGBA{G: 160, B: 80, A: 255}
		l.atLeast("button_styled", "fill", widget, near(green), widget.Dx()*widget.Dy()*6/10)
	})
}

// A badge is a disc in the color of its severity with a white count.
func TestVisualBadge(t *testing.T) {
	inThemes(t, func(l look) {
		for name, fill := range map[string]string{"badge_error": "systemRedColor", "badge_information": "systemBlueColor"} {
			picture := l.snapshot(name)
			widget := frame(picture)
			l.atLeast(name, fill, widget, near(l.color(fill)), widget.Dx()*widget.Dy()/2)
			l.atLeast(name, "white count", widget, near(l.color("whiteColor")), 6)
		}
	})
}

// The badge of a section is a gray disc at the end of the header.
func TestVisualSectionBadge(t *testing.T) {
	inThemes(t, func(l look) {
		picture := l.snapshot("section_badge")
		widget := frame(picture)
		header := image.Rect(widget.Max.X-40, widget.Min.Y, widget.Max.X, widget.Min.Y+28)
		l.atLeast("section_badge", "gray disc", header, near(l.color("systemGrayColor")), 60)
	})
}

// A separator draws a line across its middle, and a label in a gap of the
// line.
func TestVisualSeparator(t *testing.T) {
	inThemes(t, func(l look) {
		picture := l.snapshot("separator")
		widget := frame(picture)
		middle := widget.Min.Y + widget.Dy()/2
		line := image.Rect(widget.Min.X, middle-1, widget.Max.X, middle+1)
		l.atLeast("separator", "line", line, faintlyUnlike(background(picture)), widget.Dx()*8/10)
		off := image.Rect(widget.Min.X, widget.Min.Y, widget.Max.X, middle-3)
		l.atMost("separator", "marks off the line", off, faintlyUnlike(background(picture)), 0)

		labeled := l.snapshot("separator_label")
		widget = frame(labeled)
		quarter := widget.Dx() / 4
		for name, region := range map[string]image.Rectangle{
			"line before the label": image.Rect(widget.Min.X, middle-1, widget.Min.X+quarter, middle+1),
			"line after the label":  image.Rect(widget.Max.X-quarter, middle-1, widget.Max.X, middle+1),
		} {
			l.atLeast("separator_label", name, region, faintlyUnlike(background(labeled)), quarter*8/10)
		}
		center := widget.Min.X + widget.Dx()/2
		l.atLeast("separator_label", "label", image.Rect(center-10, widget.Min.Y, center+10, widget.Max.Y),
			unlike(background(labeled)), 10)
	})
}

// A range slider fills the track between its knobs with the accent color,
// and draws a light knob at each end of the range.
func TestVisualRangeSlider(t *testing.T) {
	inThemes(t, func(l look) {
		picture := l.snapshot("range_slider")
		widget := frame(picture)
		// The track starts and ends 9 points inside the slider.
		track := widget.Dx() - 18
		at := func(fraction float64) int {
			return widget.Min.X + 9 + int(fraction*float64(track))
		}
		accent := near(l.color("controlAccentColor"))
		l.atLeast("range_slider", "range fill", image.Rect(at(0.3), widget.Min.Y, at(0.7), widget.Max.Y), accent,
			(at(0.7)-at(0.3))*3)
		for name, region := range map[string]image.Rectangle{
			"fill below the range": image.Rect(widget.Min.X, widget.Min.Y, at(0.1), widget.Max.Y),
			"fill above the range": image.Rect(at(0.9), widget.Min.Y, widget.Max.X, widget.Max.Y),
		} {
			l.atMost("range_slider", name, region, accent, 0)
		}
		middle := widget.Min.Y + widget.Dy()/2
		for _, fraction := range []float64{0.2, 0.8} {
			knob := image.Rect(at(fraction)-6, middle-6, at(fraction)+6, middle+6)
			l.atLeast("range_slider", fmt.Sprintf("knob at %v", fraction), knob, near(l.color("whiteColor")), 60)
		}
	})
}

// A key recorder draws a rounded field with the text of its shortcut in the
// middle.
func TestVisualKeyRecorder(t *testing.T) {
	inThemes(t, func(l look) {
		picture := l.snapshot("key_recorder")
		widget := frame(picture)
		field := picture.NRGBAAt(widget.Min.X+4, widget.Min.Y+widget.Dy()/2)
		l.atLeast("key_recorder", "text", widget.Inset(4), unlike(field), 20)
		edge := image.Rect(widget.Min.X+8, widget.Min.Y, widget.Max.X-8, widget.Min.Y+1)
		l.atLeast("key_recorder", "border", edge, unlike(background(picture)), (widget.Dx()-16)*8/10)
	})
}

// An image fits its view and takes the position of its alignment. In a square
// view, a wide image is a band across the middle, or across the top.
func TestVisualImageAlignment(t *testing.T) {
	inThemes(t, func(l look) {
		red := near(color.NRGBA{R: 255, A: 255})
		for name, top := range map[string]int{"image_center": 10, "image_top": 0} {
			picture := l.snapshot(name)
			widget := frame(picture)
			band := image.Rect(widget.Min.X, widget.Min.Y+top, widget.Max.X, widget.Min.Y+top+20)
			l.atLeast(name, "image", band.Inset(1), red, (band.Dx()-2)*(band.Dy()-2)*9/10)
			outside := 0
			for _, region := range []image.Rectangle{
				image.Rect(widget.Min.X, widget.Min.Y, widget.Max.X, band.Min.Y),
				image.Rect(widget.Min.X, band.Max.Y, widget.Max.X, widget.Max.Y),
			} {
				outside += count(picture, region.Inset(1), red)
			}
			if outside > 0 {
				l.fail(name, "image outside its band: %d pixels", outside)
			}
		}
	})
}
