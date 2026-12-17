// Package gamepad reads game controllers. The buttons, the axes and their
// numbering follow the gamepad API of GLFW, so code ported from GLFW needs no
// translation table.
//
// A backend package finds the gamepads of a platform. Import a backend package
// for its side effect, or import input/gamepad/default to select the platform
// default:
//
//	input, err := gamepad.New(nil)
//	if err != nil {
//		return err
//	}
//	defer input.Close()
//	for _, pad := range input.Gamepads() {
//		state := pad.State()
//		if state.Buttons[gamepad.ButtonA] == gamepad.Pressed {
//			jump()
//		}
//	}
//
// An application that uses package ui does not open an Input. It gets the
// gamepads from ui.Window.Gamepads.
//
// The state of a gamepad stays current while another application is active.
package gamepad

import (
	"errors"
	"time"
)

// ErrNotSupported is the error of a feature that a gamepad or a platform does
// not have, such as Rumble on a gamepad without motors.
var ErrNotSupported = errors.New("gamepad: not supported")

// Button is a button of the standard gamepad layout. The values match
// GLFW_GAMEPAD_BUTTON_*. The names are the labels of an Xbox controller, but
// the positions decide the mapping. For example, ButtonA is the bottom face
// button on all gamepads, which has the label B on a Nintendo controller.
type Button uint8

const (
	// ButtonA is the bottom face button.
	ButtonA Button = iota

	// ButtonB is the right face button.
	ButtonB

	// ButtonX is the left face button.
	ButtonX

	// ButtonY is the top face button.
	ButtonY

	// ButtonLeftBumper is the left shoulder button.
	ButtonLeftBumper

	// ButtonRightBumper is the right shoulder button.
	ButtonRightBumper

	// ButtonBack is the left center button: Back, View, Select, Share or
	// Minus.
	ButtonBack

	// ButtonStart is the right center button: Start, Menu, Options or Plus.
	ButtonStart

	// ButtonGuide is the logo button. Some platforms keep it for the system.
	ButtonGuide

	// ButtonLeftThumb is the click of the left stick.
	ButtonLeftThumb

	// ButtonRightThumb is the click of the right stick.
	ButtonRightThumb

	// ButtonDPadUp is the up direction of the directional pad.
	ButtonDPadUp

	// ButtonDPadRight is the right direction of the directional pad.
	ButtonDPadRight

	// ButtonDPadDown is the down direction of the directional pad.
	ButtonDPadDown

	// ButtonDPadLeft is the left direction of the directional pad.
	ButtonDPadLeft

	// ButtonCount is the number of buttons in a State.
	ButtonCount = 15
)

// The labels of a PlayStation controller.
const (
	// ButtonCross is the bottom face button.
	ButtonCross = ButtonA

	// ButtonCircle is the right face button.
	ButtonCircle = ButtonB

	// ButtonSquare is the left face button.
	ButtonSquare = ButtonX

	// ButtonTriangle is the top face button.
	ButtonTriangle = ButtonY
)

// Axis is an analog control of the standard gamepad layout. The values match
// GLFW_GAMEPAD_AXIS_*. Every axis goes from -1 to 1. On a stick, right and
// down are positive. A trigger is at -1 when it is released and at 1 when it
// is fully pressed.
type Axis uint8

const (
	// AxisLeftX is the horizontal position of the left stick.
	AxisLeftX Axis = iota

	// AxisLeftY is the vertical position of the left stick.
	AxisLeftY

	// AxisRightX is the horizontal position of the right stick.
	AxisRightX

	// AxisRightY is the vertical position of the right stick.
	AxisRightY

	// AxisLeftTrigger is the position of the left trigger.
	AxisLeftTrigger

	// AxisRightTrigger is the position of the right trigger.
	AxisRightTrigger

	// AxisCount is the number of axes in a State.
	AxisCount = 6
)

// ButtonAction is the state of a button.
type ButtonAction uint8

const (
	// Released is a button that is up.
	Released ButtonAction = 0

	// Pressed is a button that is down.
	Pressed ButtonAction = 1
)

// State is the condition of all controls of a gamepad at one time, as in
// GLFWgamepadstate. It is a value: keep the State of the previous frame and
// compare it with the new State to find presses and releases.
type State struct {
	// Buttons holds the state of each Button.
	Buttons [ButtonCount]ButtonAction

	// Axes holds the position of each Axis.
	Axes [AxisCount]float32
}

// RestState returns the State of a gamepad that nobody touches: all buttons
// are released, the sticks are at the center and the triggers are at -1.
func RestState() State {
	var state State
	state.Axes[AxisLeftTrigger] = -1
	state.Axes[AxisRightTrigger] = -1
	return state
}

// Gamepad is one connected game controller. The methods of a Gamepad are safe
// for concurrent use.
type Gamepad interface {
	// ID identifies the gamepad while it stays connected. A ui window uses
	// the same value in ui.DeviceChangeEvent.DeviceID.
	ID() int

	// Name returns the name of the gamepad that the system reports.
	Name() string

	// State returns the current state of the controls. After the gamepad
	// disconnects, State returns RestState.
	State() State

	// Rumble turns the motors of the gamepad for a duration. low is the
	// strength of the low-frequency motor, usually in the left grip, and high
	// is the strength of the high-frequency motor, usually in the right
	// grip. A strength goes from 0 to 1. A new call replaces the rumble that
	// runs. Strengths of zero, or a duration of zero or less, stop it. Rumble returns ErrNotSupported if
	// the gamepad has no motors.
	Rumble(low, high float32, duration time.Duration) error
}
