//go:build darwin && cgo

// Package gamecontroller registers the GameController framework backend on
// macOS. It reads the controllers that the system supports, such as Xbox,
// PlayStation and Nintendo controllers, and turns their motors through Core
// Haptics.
//
//	import _ "github.com/bluescreen10/gamekit/input/gamepad/gamecontroller"
//
// The framework updates the controllers on the main run loop. A program with
// package ui runs it in PollEvents. A program without package ui must run the
// main run loop itself, or the list of gamepads and their state do not change.
package gamecontroller

import (
	"errors"
	"sync"
	"time"

	"github.com/bluescreen10/gamekit/input/gamepad"
	"github.com/bluescreen10/gamekit/internal/objc"
)

// BackendName is the name of the backend in the gamepad registry.
const BackendName = "gamecontroller"

func init() {
	gamepad.RegisterBackend(BackendName, newBackend)
}

var (
	selArray                              = objc.Selector("array")
	selArrayWithObject                    = objc.Selector("arrayWithObject:")
	selAlloc                              = objc.Selector("alloc")
	selContainsObject                     = objc.Selector("containsObject:")
	selControllers                        = objc.Selector("controllers")
	selCount                              = objc.Selector("count")
	selCreateEngineWithLocality           = objc.Selector("createEngineWithLocality:")
	selCreatePlayerWithPatternError       = objc.Selector("createPlayerWithPattern:error:")
	selDpad                               = objc.Selector("dpad")
	selDown                               = objc.Selector("down")
	selExtendedGamepad                    = objc.Selector("extendedGamepad")
	selHaptics                            = objc.Selector("haptics")
	selHash                               = objc.Selector("hash")
	selInitWithEventsParametersError      = objc.Selector("initWithEvents:parameters:error:")
	selInitWithEventTypeParametersTimeDur = objc.Selector("initWithEventType:parameters:relativeTime:duration:")
	selInitWithParameterIDValue           = objc.Selector("initWithParameterID:value:")
	selIsPressed                          = objc.Selector("isPressed")
	selLeft                               = objc.Selector("left")
	selObjectAtIndex                      = objc.Selector("objectAtIndex:")
	selRelease                            = objc.Selector("release")
	selRespondsToSelector                 = objc.Selector("respondsToSelector:")
	selRetain                             = objc.Selector("retain")
	selRight                              = objc.Selector("right")
	selSetShouldMonitorBackgroundEvents   = objc.Selector("setShouldMonitorBackgroundEvents:")
	selStartAndReturnError                = objc.Selector("startAndReturnError:")
	selStartAtTimeError                   = objc.Selector("startAtTime:error:")
	selStopAtTimeError                    = objc.Selector("stopAtTime:error:")
	selStopWithCompletionHandler          = objc.Selector("stopWithCompletionHandler:")
	selSupportedLocalities                = objc.Selector("supportedLocalities")
	selUp                                 = objc.Selector("up")
	selUTF8String                         = objc.Selector("UTF8String")
	selValue                              = objc.Selector("value")
	selVendorName                         = objc.Selector("vendorName")
	selXAxis                              = objc.Selector("xAxis")
	selYAxis                              = objc.Selector("yAxis")
)

// buttonSelectors are the properties of GCExtendedGamepad that return the
// buttons, by gamepad.Button. The framework names the face buttons by
// position, as package gamepad does. The directional pad is separate.
var buttonSelectors = map[gamepad.Button]objc.Sel{
	gamepad.ButtonA:           objc.Selector("buttonA"),
	gamepad.ButtonB:           objc.Selector("buttonB"),
	gamepad.ButtonX:           objc.Selector("buttonX"),
	gamepad.ButtonY:           objc.Selector("buttonY"),
	gamepad.ButtonLeftBumper:  objc.Selector("leftShoulder"),
	gamepad.ButtonRightBumper: objc.Selector("rightShoulder"),
	gamepad.ButtonBack:        objc.Selector("buttonOptions"),
	gamepad.ButtonStart:       objc.Selector("buttonMenu"),
	gamepad.ButtonGuide:       objc.Selector("buttonHome"),
	gamepad.ButtonLeftThumb:   objc.Selector("leftThumbstickButton"),
	gamepad.ButtonRightThumb:  objc.Selector("rightThumbstickButton"),
}

var (
	selLeftThumbstick  = objc.Selector("leftThumbstick")
	selRightThumbstick = objc.Selector("rightThumbstick")
	selLeftTrigger     = objc.Selector("leftTrigger")
	selRightTrigger    = objc.Selector("rightTrigger")
)

// maxHapticDuration is the longest continuous event that Core Haptics plays.
const maxHapticDuration = 30 * time.Second

func newBackend() gamepad.Backend {
	return &Backend{}
}

// Backend is the GameController backend. Its zero value is ready for Open.
type Backend struct {
	isOpen bool
	class  objc.ID
	// pads holds the gamepads by GCController.
	pads map[objc.ID]*pad
}

// Open finds the framework and asks it for controller input while another
// application is active.
func (b *Backend) Open() error {
	if b.isOpen {
		return errors.New("gamecontroller: backend is already open")
	}
	b.class = objc.Class("GCController")
	if b.class == 0 {
		return errors.New("gamecontroller: the GameController framework is not available")
	}
	if objc.SendBO(b.class, selRespondsToSelector, uintptr(selSetShouldMonitorBackgroundEvents)) {
		objc.SendVO(b.class, selSetShouldMonitorBackgroundEvents, 1)
	}
	b.pads = map[objc.ID]*pad{}
	b.isOpen = true
	return nil
}

// Gamepads returns the controllers with the extended gamepad profile.
func (b *Backend) Gamepads() []gamepad.Gamepad {
	defer objc.AutoreleasePool()()

	controllers := objc.ID(objc.SendO(b.class, selControllers))
	count := int(objc.SendO(controllers, selCount))
	present := map[objc.ID]bool{}
	var result []gamepad.Gamepad
	for i := range count {
		controller := objc.ID(objc.SendOO(controllers, selObjectAtIndex, uintptr(i)))
		profile := objc.ID(objc.SendO(controller, selExtendedGamepad))
		if profile == 0 {
			continue
		}
		present[controller] = true
		p := b.pads[controller]
		if p == nil {
			p = newPad(controller, profile)
			b.pads[controller] = p
		}
		result = append(result, p)
	}
	for controller, p := range b.pads {
		if !present[controller] {
			p.disconnect()
			delete(b.pads, controller)
		}
	}
	return result
}

// Close releases all controllers.
func (b *Backend) Close() error {
	for controller, p := range b.pads {
		p.disconnect()
		delete(b.pads, controller)
	}
	b.isOpen = false
	return nil
}

// pad is one GCController.
type pad struct {
	id   int
	name string

	mu sync.Mutex
	// controller and profile are retained. They are 0 after the controller
	// disconnects.
	controller objc.ID
	profile    objc.ID
	// buttons holds the GCControllerButtonInput of each button, or 0 for a
	// button that the controller does not have.
	buttons [gamepad.ButtonCount]objc.ID
	// rumble holds the haptic engines. It is nil until the first Rumble.
	rumble *rumble
}

func newPad(controller, profile objc.ID) *pad {
	objc.SendO(controller, selRetain)
	objc.SendO(profile, selRetain)
	p := &pad{
		id:         int(objc.SendO(controller, selHash) & 0x7fffffff),
		name:       goString(objc.ID(objc.SendO(controller, selVendorName))),
		controller: controller,
		profile:    profile,
	}
	if p.name == "" {
		p.name = "Gamepad"
	}
	for button, selector := range buttonSelectors {
		if objc.SendBO(profile, selRespondsToSelector, uintptr(selector)) {
			p.buttons[button] = objc.ID(objc.SendO(profile, selector))
		}
	}
	dpad := objc.ID(objc.SendO(profile, selDpad))
	p.buttons[gamepad.ButtonDPadUp] = objc.ID(objc.SendO(dpad, selUp))
	p.buttons[gamepad.ButtonDPadRight] = objc.ID(objc.SendO(dpad, selRight))
	p.buttons[gamepad.ButtonDPadDown] = objc.ID(objc.SendO(dpad, selDown))
	p.buttons[gamepad.ButtonDPadLeft] = objc.ID(objc.SendO(dpad, selLeft))
	return p
}

func goString(text objc.ID) string {
	if text == 0 {
		return ""
	}
	return objc.GoString(objc.SendU(text, selUTF8String))
}

// ID returns the hash of the GCController.
func (p *pad) ID() int {
	return p.id
}

// Name returns the vendor name of the controller.
func (p *pad) Name() string {
	return p.name
}

// State reads the elements of the extended gamepad profile.
func (p *pad) State() gamepad.State {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.profile == 0 {
		return gamepad.RestState()
	}

	var state gamepad.State
	for button, element := range p.buttons {
		if element != 0 && objc.SendB(element, selIsPressed) {
			state.Buttons[button] = gamepad.Pressed
		}
	}
	// The framework reports up as positive. Package gamepad reports down as
	// positive, as GLFW does.
	left := objc.ID(objc.SendO(p.profile, selLeftThumbstick))
	right := objc.ID(objc.SendO(p.profile, selRightThumbstick))
	state.Axes[gamepad.AxisLeftX] = axisValue(left, selXAxis)
	state.Axes[gamepad.AxisLeftY] = -axisValue(left, selYAxis)
	state.Axes[gamepad.AxisRightX] = axisValue(right, selXAxis)
	state.Axes[gamepad.AxisRightY] = -axisValue(right, selYAxis)
	// A trigger goes from 0 to 1 in the framework.
	leftTrigger := objc.ID(objc.SendO(p.profile, selLeftTrigger))
	rightTrigger := objc.ID(objc.SendO(p.profile, selRightTrigger))
	state.Axes[gamepad.AxisLeftTrigger] = objc.SendF(leftTrigger, selValue)*2 - 1
	state.Axes[gamepad.AxisRightTrigger] = objc.SendF(rightTrigger, selValue)*2 - 1
	return state
}

// axisValue returns the value of one axis of a GCControllerDirectionPad.
func axisValue(stick objc.ID, axis objc.Sel) float32 {
	return objc.SendF(objc.ID(objc.SendO(stick, axis)), selValue)
}

// Rumble plays a continuous haptic event on the motors of the controller.
func (p *pad) Rumble(low, high float32, duration time.Duration) error {
	defer objc.AutoreleasePool()()

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.controller == 0 {
		return errors.New("gamecontroller: gamepad is disconnected")
	}
	if p.rumble == nil {
		r, err := newRumble(p.controller)
		if err != nil {
			return err
		}
		p.rumble = r
	}
	if duration <= 0 {
		low, high = 0, 0
	}
	return p.rumble.play(low, high, min(duration, maxHapticDuration))
}

// disconnect stops the rumble and releases the controller.
func (p *pad) disconnect() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.controller == 0 {
		return
	}
	if p.rumble != nil {
		p.rumble.close()
		p.rumble = nil
	}
	p.buttons = [gamepad.ButtonCount]objc.ID{}
	objc.SendV(p.profile, selRelease)
	objc.SendV(p.controller, selRelease)
	p.profile = 0
	p.controller = 0
}

// rumble holds the haptic engines of a controller. A controller with a
// motor in each handle gets one engine for each, so that the two strengths
// stay separate. Another controller gets one engine for the whole device.
type rumble struct {
	// low and high are the engines of the low- and high-frequency motors.
	// They are the same engine when the controller has one locality.
	low, high objc.ID
	// lowPlayer and highPlayer are the players that run, or 0.
	lowPlayer, highPlayer objc.ID
}

func newRumble(controller objc.ID) (*rumble, error) {
	haptics := objc.ID(objc.SendO(controller, selHaptics))
	if haptics == 0 {
		return nil, gamepad.ErrNotSupported
	}
	localities := objc.ID(objc.SendO(haptics, selSupportedLocalities))
	leftHandle := objc.SymbolObject("GCHapticsLocalityLeftHandle")
	rightHandle := objc.SymbolObject("GCHapticsLocalityRightHandle")

	r := &rumble{}
	if objc.SendBO(localities, selContainsObject, uintptr(leftHandle)) &&
		objc.SendBO(localities, selContainsObject, uintptr(rightHandle)) {
		r.low = startEngine(haptics, leftHandle)
		r.high = startEngine(haptics, rightHandle)
	} else {
		r.low = startEngine(haptics, objc.SymbolObject("GCHapticsLocalityDefault"))
		r.high = r.low
	}
	if r.low == 0 || r.high == 0 {
		r.close()
		return nil, errors.New("gamecontroller: cannot start the haptic engine")
	}
	return r, nil
}

// startEngine creates and starts a retained CHHapticEngine for a locality, or
// returns 0.
func startEngine(haptics, locality objc.ID) objc.ID {
	engine := objc.ID(objc.SendOO(haptics, selCreateEngineWithLocality, uintptr(locality)))
	if engine == 0 {
		return 0
	}
	objc.SendO(engine, selRetain)
	if !objc.SendBO(engine, selStartAndReturnError, 0) {
		objc.SendV(engine, selRelease)
		return 0
	}
	return engine
}

// play replaces the players that run with new ones. The caller drains an
// autorelease pool.
func (r *rumble) play(low, high float32, duration time.Duration) error {
	if r.low == r.high {
		stopPlayer(&r.lowPlayer)
		player, err := startPlayer(r.low, max(low, high), duration)
		r.lowPlayer = player
		return err
	}
	stopPlayer(&r.lowPlayer)
	stopPlayer(&r.highPlayer)
	player, err := startPlayer(r.low, low, duration)
	r.lowPlayer = player
	if err != nil {
		return err
	}
	player, err = startPlayer(r.high, high, duration)
	r.highPlayer = player
	return err
}

// startPlayer plays a continuous event with an intensity on an engine and
// returns the retained player. An intensity of zero plays nothing.
func startPlayer(engine objc.ID, intensity float32, duration time.Duration) (objc.ID, error) {
	intensity = min(max(intensity, 0), 1)
	if intensity == 0 {
		return 0, nil
	}

	parameter := objc.ID(objc.SendOOF(alloc("CHHapticEventParameter"), selInitWithParameterIDValue,
		uintptr(objc.SymbolObject("CHHapticEventParameterIDHapticIntensity")), intensity))
	defer objc.SendV(parameter, selRelease)
	parameters := objc.SendOO(objc.Class("NSArray"), selArrayWithObject, uintptr(parameter))

	event := objc.ID(objc.SendOOODD(alloc("CHHapticEvent"), selInitWithEventTypeParametersTimeDur,
		uintptr(objc.SymbolObject("CHHapticEventTypeHapticContinuous")), parameters, 0, duration.Seconds()))
	defer objc.SendV(event, selRelease)
	events := objc.SendOO(objc.Class("NSArray"), selArrayWithObject, uintptr(event))

	none := objc.SendO(objc.Class("NSArray"), selArray)
	pattern := objc.ID(objc.SendOOOO(alloc("CHHapticPattern"), selInitWithEventsParametersError, events, none, 0))
	if pattern == 0 {
		return 0, errors.New("gamecontroller: cannot make the haptic pattern")
	}
	defer objc.SendV(pattern, selRelease)

	player := objc.ID(objc.SendOOO(engine, selCreatePlayerWithPatternError, uintptr(pattern), 0))
	if player == 0 {
		return 0, errors.New("gamecontroller: cannot make the haptic player")
	}
	// The system stops an engine, for example after a time without use or
	// when the controller disconnects. A player of a stopped engine raises an
	// exception, so the calls catch it. Start the engine again once.
	if !objc.SendBDOCatching(player, selStartAtTimeError, 0, 0) {
		objc.SendBO(engine, selStartAndReturnError, 0)
		if !objc.SendBDOCatching(player, selStartAtTimeError, 0, 0) {
			return 0, errors.New("gamecontroller: cannot start the haptic player")
		}
	}
	objc.SendO(player, selRetain)
	return player, nil
}

// stopPlayer stops and releases a player, and sets it to 0. A player of an
// engine that the system stopped raises an exception, which stopPlayer
// ignores: the player does not play.
func stopPlayer(player *objc.ID) {
	if *player == 0 {
		return
	}
	objc.SendBDOCatching(*player, selStopAtTimeError, 0, 0)
	objc.SendV(*player, selRelease)
	*player = 0
}

// close stops the players and the engines and releases them.
func (r *rumble) close() {
	stopPlayer(&r.lowPlayer)
	stopPlayer(&r.highPlayer)
	for _, engine := range []objc.ID{r.low, r.high} {
		if engine != 0 {
			objc.SendVO(engine, selStopWithCompletionHandler, 0)
			objc.SendV(engine, selRelease)
		}
		if r.low == r.high {
			break
		}
	}
	r.low, r.high = 0, 0
}

func alloc(class string) objc.ID {
	return objc.ID(objc.SendO(objc.Class(class), selAlloc))
}
