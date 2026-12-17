//go:build darwin && cgo

package gamecontroller

import (
	"errors"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/internal/objc"
)

// The fakes are classes that Go defines with the messages that the backend
// sends to GCController and to the haptic engines. They let the tests run
// the backend without a controller.

// fakeElement is a GCControllerButtonInput or a GCControllerAxisInput.
type fakeElement struct {
	pressed bool
	value   float32
}

// fakeStick is a GCControllerDirectionPad. Its fields are fake elements.
type fakeStick struct {
	xAxis, yAxis, up, down, left, right objc.ID
}

// fakeProfile is a GCExtendedGamepad. It has no buttonHome, as a controller
// without a Guide button.
type fakeProfile struct {
	elements map[string]objc.ID
}

// fakeController is a GCController.
type fakeController struct {
	vendorName objc.ID
	profile    objc.ID
	haptics    objc.ID
}

// fakeHaptics is a GCDeviceHaptics.
type fakeHaptics struct {
	localities objc.ID
	// failEngineStart makes the engines that it creates fail to start.
	failEngineStart bool
	engines         []*fakeEngine
}

// fakeEngine is a CHHapticEngine.
type fakeEngine struct {
	failStart bool
	starts    int
	stops     int
	// failPlayerStarts is the number of player starts that fail before one
	// works.
	failPlayerStarts int
	players          []*fakePlayer
}

// fakePlayer is a CHHapticPatternPlayer.
type fakePlayer struct {
	engine *fakeEngine
	starts int
	stops  int
}

// profileElements are the properties of the fake profile.
var profileElements = []string{
	"buttonA", "buttonB", "buttonX", "buttonY", "leftShoulder", "rightShoulder",
	"buttonOptions", "buttonMenu", "leftThumbstickButton", "rightThumbstickButton",
	"dpad", "leftThumbstick", "rightThumbstick", "leftTrigger", "rightTrigger",
}

var (
	defineFakesOnce sync.Once
	// fakeControllers is the NSMutableArray that +[GKTestController
	// controllers] returns.
	fakeControllers objc.ID
)

func defineFakes() {
	defineFakesOnce.Do(func() {
		objc.DefineClass("GKTestElement", "NSObject", nil,
			objc.Method{Selector: "isPressed", Shape: "b:", Function: func(self objc.ID) bool {
				return objc.Bound(self).(*fakeElement).pressed
			}},
			objc.Method{Selector: "value", Shape: "f:", Function: func(self objc.ID) float32 {
				return objc.Bound(self).(*fakeElement).value
			}},
		)

		stick := func(self objc.ID) *fakeStick { return objc.Bound(self).(*fakeStick) }
		objc.DefineClass("GKTestStick", "NSObject", nil,
			objc.Method{Selector: "xAxis", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(stick(self).xAxis) }},
			objc.Method{Selector: "yAxis", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(stick(self).yAxis) }},
			objc.Method{Selector: "up", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(stick(self).up) }},
			objc.Method{Selector: "down", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(stick(self).down) }},
			objc.Method{Selector: "left", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(stick(self).left) }},
			objc.Method{Selector: "right", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(stick(self).right) }},
		)

		var profileMethods []objc.Method
		for _, name := range profileElements {
			profileMethods = append(profileMethods, objc.Method{Selector: name, Shape: "o:", Function: func(self objc.ID) uintptr {
				return uintptr(objc.Bound(self).(*fakeProfile).elements[name])
			}})
		}
		objc.DefineClass("GKTestProfile", "NSObject", nil, profileMethods...)

		controller := func(self objc.ID) *fakeController { return objc.Bound(self).(*fakeController) }
		objc.DefineClass("GKTestController", "NSObject", nil,
			objc.Method{Selector: "+controllers", Shape: "o:", Function: func(objc.ID) uintptr { return uintptr(fakeControllers) }},
			objc.Method{Selector: "extendedGamepad", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(controller(self).profile) }},
			objc.Method{Selector: "vendorName", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(controller(self).vendorName) }},
			objc.Method{Selector: "haptics", Shape: "o:", Function: func(self objc.ID) uintptr { return uintptr(controller(self).haptics) }},
		)

		objc.DefineClass("GKTestHaptics", "NSObject", nil,
			objc.Method{Selector: "supportedLocalities", Shape: "o:", Function: func(self objc.ID) uintptr {
				return uintptr(objc.Bound(self).(*fakeHaptics).localities)
			}},
			objc.Method{Selector: "createEngineWithLocality:", Shape: "o:o", Function: func(self objc.ID, _ uintptr) uintptr {
				haptics := objc.Bound(self).(*fakeHaptics)
				engine := &fakeEngine{failStart: haptics.failEngineStart}
				haptics.engines = append(haptics.engines, engine)
				return uintptr(newFake("GKTestEngine", engine))
			}},
		)

		engine := func(self objc.ID) *fakeEngine { return objc.Bound(self).(*fakeEngine) }
		objc.DefineClass("GKTestEngine", "NSObject", nil,
			objc.Method{Selector: "startAndReturnError:", Shape: "b:o", Function: func(self objc.ID, _ uintptr) bool {
				e := engine(self)
				e.starts++
				return !e.failStart
			}},
			objc.Method{Selector: "stopWithCompletionHandler:", Shape: "v:o", Function: func(self objc.ID, _ uintptr) {
				engine(self).stops++
			}},
			objc.Method{Selector: "createPlayerWithPattern:error:", Shape: "o:oo", Function: func(self objc.ID, pattern, _ uintptr) uintptr {
				if pattern == 0 {
					return 0
				}
				e := engine(self)
				player := &fakePlayer{engine: e}
				e.players = append(e.players, player)
				return uintptr(newFake("GKTestPlayer", player))
			}},
		)

		player := func(self objc.ID) *fakePlayer { return objc.Bound(self).(*fakePlayer) }
		objc.DefineClass("GKTestPlayer", "NSObject", nil,
			objc.Method{Selector: "startAtTime:error:", Shape: "b:do", Function: func(self objc.ID, _ float64, _ uintptr) bool {
				p := player(self)
				if p.engine.failPlayerStarts > 0 {
					p.engine.failPlayerStarts--
					return false
				}
				p.starts++
				return true
			}},
			objc.Method{Selector: "stopAtTime:error:", Shape: "b:do", Function: func(self objc.ID, _ float64, _ uintptr) bool {
				player(self).stops++
				return true
			}},
		)

		fakeControllers = objc.ID(objc.SendO(objc.Class("NSMutableArray"), objc.Selector("new")))
	})
}

// newFake returns a new object of a fake class with its Go state. The tests
// keep the objects until the process ends.
func newFake(class string, state any) objc.ID {
	object := objc.ID(objc.SendO(objc.Class(class), objc.Selector("new")))
	objc.Bind(object, state)
	return object
}

func newFakeString(text string) objc.ID {
	const utf8Encoding = 4
	object := objc.ID(objc.SendO(objc.Class("NSString"), selAlloc))
	return objc.ID(objc.SendOUOO(object, objc.Selector("initWithBytes:length:encoding:"),
		unsafe.Pointer(unsafe.StringData(text)), uintptr(len(text)), utf8Encoding))
}

// newFakeArray returns a new NSMutableArray with the objects.
func newFakeArray(objects ...objc.ID) objc.ID {
	array := objc.ID(objc.SendO(objc.Class("NSMutableArray"), objc.Selector("new")))
	for _, object := range objects {
		objc.SendVO(array, objc.Selector("addObject:"), uintptr(object))
	}
	return array
}

// fakePad holds the elements of a fake controller, to set its state.
type fakePad struct {
	controller objc.ID
	elements   map[string]*fakeElement
	sticks     map[string]*fakeStick
}

// newFakePad makes a fake controller with all the elements of the fake
// profile. haptics may be 0 for a controller without motors.
func newFakePad(name string, haptics objc.ID) *fakePad {
	pad := &fakePad{elements: map[string]*fakeElement{}, sticks: map[string]*fakeStick{}}
	element := func(key string) objc.ID {
		e := &fakeElement{}
		pad.elements[key] = e
		return newFake("GKTestElement", e)
	}
	profile := &fakeProfile{elements: map[string]objc.ID{}}
	for _, name := range profileElements {
		switch name {
		case "dpad", "leftThumbstick", "rightThumbstick":
			s := &fakeStick{
				xAxis: element(name + ".x"), yAxis: element(name + ".y"),
				up: element(name + ".up"), down: element(name + ".down"),
				left: element(name + ".left"), right: element(name + ".right"),
			}
			pad.sticks[name] = s
			profile.elements[name] = newFake("GKTestStick", s)
		default:
			profile.elements[name] = element(name)
		}
	}
	pad.controller = newFake("GKTestController", &fakeController{
		vendorName: newFakeString(name),
		profile:    newFake("GKTestProfile", profile),
		haptics:    haptics,
	})
	return pad
}

// newFakeHaptics returns fake haptics with the localities, which are names
// of GCHapticsLocality constants.
func newFakeHaptics(localities ...string) (objc.ID, *fakeHaptics) {
	var objects []objc.ID
	for _, name := range localities {
		objects = append(objects, objc.SymbolObject(name))
	}
	haptics := &fakeHaptics{localities: newFakeArray(objects...)}
	return newFake("GKTestHaptics", haptics), haptics
}

// setFakeControllers sets the controllers that the fake framework reports.
func setFakeControllers(controllers ...objc.ID) {
	objc.SendV(fakeControllers, objc.Selector("removeAllObjects"))
	for _, controller := range controllers {
		objc.SendVO(fakeControllers, objc.Selector("addObject:"), uintptr(controller))
	}
}

// openFakeBackend opens a backend that reads the fake controllers.
func openFakeBackend(t *testing.T) *Backend {
	t.Helper()
	defineFakes()
	setFakeControllers()
	backend := &Backend{}
	if err := backend.Open(); err != nil {
		t.Fatal(err)
	}
	backend.class = objc.Class("GKTestController")
	t.Cleanup(func() {
		backend.Close()
		setFakeControllers()
	})
	return backend
}

func TestOpenTwice(t *testing.T) {
	backend := openFakeBackend(t)
	if err := backend.Open(); err == nil {
		t.Fatal("second Open returned no error")
	}
}

func TestFakeState(t *testing.T) {
	backend := openFakeBackend(t)
	fake := newFakePad("Test Pad", 0)
	// A controller without the extended gamepad profile is not a gamepad.
	other := newFake("GKTestController", &fakeController{})
	setFakeControllers(other, fake.controller)

	pads := backend.Gamepads()
	if len(pads) != 1 {
		t.Fatalf("got %d gamepads, want 1", len(pads))
	}
	pad := pads[0]
	if pad.Name() != "Test Pad" {
		t.Errorf("Name = %q, want %q", pad.Name(), "Test Pad")
	}
	if pad.ID() < 0 {
		t.Errorf("ID = %d, want 0 or more", pad.ID())
	}
	if got := backend.Gamepads(); len(got) != 1 || got[0] != pad {
		t.Errorf("second Gamepads returned %v, want the same gamepad", got)
	}

	if got, want := pad.State(), (gamepad.State{Axes: [gamepad.AxisCount]float32{0, 0, 0, 0, -1, -1}}); got != want {
		t.Errorf("rest State = %+v, want %+v", got, want)
	}

	fake.elements["buttonA"].pressed = true
	fake.elements["buttonMenu"].pressed = true
	fake.elements["dpad.up"].pressed = true
	fake.elements["leftThumbstick.x"].value = 0.5
	fake.elements["leftThumbstick.y"].value = 0.25
	fake.elements["rightThumbstick.y"].value = -1
	fake.elements["leftTrigger"].value = 1
	fake.elements["rightTrigger"].value = 0.5
	state := pad.State()
	for button, want := range map[gamepad.Button]gamepad.ButtonAction{
		gamepad.ButtonA:      gamepad.Pressed,
		gamepad.ButtonStart:  gamepad.Pressed,
		gamepad.ButtonDPadUp: gamepad.Pressed,
		gamepad.ButtonB:      gamepad.Released,
		gamepad.ButtonGuide:  gamepad.Released,
	} {
		if state.Buttons[button] != want {
			t.Errorf("button %d = %d, want %d", button, state.Buttons[button], want)
		}
	}
	// The framework reports up as positive, and package gamepad down.
	wantAxes := [gamepad.AxisCount]float32{0.5, -0.25, 0, 1, 1, 0}
	if state.Axes != wantAxes {
		t.Errorf("axes = %v, want %v", state.Axes, wantAxes)
	}

	// Without motors, Rumble is not supported.
	if err := pad.Rumble(1, 1, time.Second); !errors.Is(err, gamepad.ErrNotSupported) {
		t.Errorf("Rumble without haptics = %v, want ErrNotSupported", err)
	}

	// The controller disconnects.
	setFakeControllers()
	if got := backend.Gamepads(); len(got) != 0 {
		t.Fatalf("got %d gamepads after disconnect, want 0", len(got))
	}
	if got := pad.State(); got != gamepad.RestState() {
		t.Errorf("State after disconnect = %+v, want RestState", got)
	}
	if err := pad.Rumble(1, 1, time.Second); err == nil {
		t.Error("Rumble after disconnect returned no error")
	}
}

func TestFakeRumbleTwoMotors(t *testing.T) {
	backend := openFakeBackend(t)
	hapticsObject, haptics := newFakeHaptics("GCHapticsLocalityLeftHandle", "GCHapticsLocalityRightHandle")
	fake := newFakePad("Two Motors", hapticsObject)
	setFakeControllers(fake.controller)
	pad := backend.Gamepads()[0]

	if err := pad.Rumble(0.5, 1, 100*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if len(haptics.engines) != 2 {
		t.Fatalf("got %d engines, want one for each handle", len(haptics.engines))
	}
	low, high := haptics.engines[0], haptics.engines[1]
	if len(low.players) != 1 || low.players[0].starts != 1 || len(high.players) != 1 || high.players[0].starts != 1 {
		t.Fatalf("each engine should play one player")
	}

	// A new rumble stops the players that run. A strength of zero plays
	// nothing on its motor.
	if err := pad.Rumble(0, 1, time.Hour); err != nil {
		t.Fatal(err)
	}
	if low.players[0].stops != 1 || high.players[0].stops != 1 {
		t.Error("a new rumble did not stop the players that run")
	}
	if len(low.players) != 1 || len(high.players) != 2 {
		t.Errorf("got %d low and %d high players, want 1 and 2", len(low.players), len(high.players))
	}

	// A duration of zero stops the rumble.
	if err := pad.Rumble(1, 1, 0); err != nil {
		t.Fatal(err)
	}
	if high.players[1].stops != 1 || len(high.players) != 2 {
		t.Error("Rumble with no duration did not stop the rumble")
	}

	// The system stopped the engine: the player starts after the engine
	// starts again.
	low.failPlayerStarts = 1
	if err := pad.Rumble(1, 0, time.Second); err != nil {
		t.Fatal(err)
	}
	if low.starts != 2 {
		t.Errorf("engine starts = %d, want 2", low.starts)
	}
	// The engine does not start again.
	low.failPlayerStarts = 2
	if err := pad.Rumble(1, 0, time.Second); err == nil {
		t.Error("Rumble with an engine that does not start returned no error")
	}

	// The disconnect stops the engines.
	setFakeControllers()
	backend.Gamepads()
	if low.stops != 1 || high.stops != 1 {
		t.Errorf("engine stops = %d and %d, want 1 and 1", low.stops, high.stops)
	}
}

func TestFakeRumbleOneMotor(t *testing.T) {
	backend := openFakeBackend(t)
	hapticsObject, haptics := newFakeHaptics("GCHapticsLocalityDefault")
	fake := newFakePad("One Motor", hapticsObject)
	setFakeControllers(fake.controller)
	pad := backend.Gamepads()[0]

	if err := pad.Rumble(0.25, 0.75, time.Minute); err != nil {
		t.Fatal(err)
	}
	if len(haptics.engines) != 1 {
		t.Fatalf("got %d engines, want 1", len(haptics.engines))
	}
	engine := haptics.engines[0]
	if err := pad.Rumble(0.25, 0.75, time.Minute); err != nil {
		t.Fatal(err)
	}
	if len(engine.players) != 2 || engine.players[0].stops != 1 {
		t.Error("the second rumble did not replace the first")
	}

	// Close stops the engine.
	backend.Close()
	if engine.stops != 1 {
		t.Errorf("engine stops = %d, want 1", engine.stops)
	}
}

func TestFakeRumbleEngineFails(t *testing.T) {
	backend := openFakeBackend(t)
	hapticsObject, haptics := newFakeHaptics("GCHapticsLocalityDefault")
	haptics.failEngineStart = true
	fake := newFakePad("", hapticsObject)
	setFakeControllers(fake.controller)
	pad := backend.Gamepads()[0]

	if pad.Name() != "Gamepad" {
		t.Errorf("Name without a vendor name = %q, want %q", pad.Name(), "Gamepad")
	}
	if err := pad.Rumble(1, 1, time.Second); err == nil {
		t.Error("Rumble with an engine that does not start returned no error")
	}
}
