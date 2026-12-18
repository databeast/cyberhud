package ui

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/hardware/input"
)

// InputSet says which of the optional inputs a panel has wired.
type InputSet uint8

const (
	HasKey1 InputSet = 1 << iota
	HasKey2
	HasKey3
	HasJoyPress
)

// Has reports whether every input in want is in s.
func (s InputSet) Has(want InputSet) bool { return s&want == want }

// BuildInputMapper creates a hardware-to-action adapter for the inputs the
// panel has. The joystick directions are always mapped.
func BuildInputMapper(inputs InputSet) InputMapper {
	only := func(in InputSet, act modeapi.Action) modeapi.Action {
		if inputs.Has(in) {
			return act
		}
		return modeapi.None
	}
	return func(ev input.Event) Action {
		switch ev.Key {
		case input.Key2:
			return only(HasKey2, modeapi.Up)
		case input.Key3:
			return only(HasKey3, modeapi.Down)
		case input.JoyUp:
			return modeapi.Up
		case input.JoyDown:
			return modeapi.Down
		case input.JoyLeft:
			return modeapi.Left
		case input.JoyRight:
			return modeapi.Right
		case input.Key1:
			return only(HasKey1, modeapi.Primary)
		case input.JoyPressed:
			return only(HasJoyPress, modeapi.Secondary)
		default:
			return modeapi.None
		}
	}
}
