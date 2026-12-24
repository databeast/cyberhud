package gpio

import (
	"errors"
	"fmt"

	"periph.io/x/conn/v3/gpio"
)

// Function is what a pin can be set to: released, an output at a level, or an
// input with a pull. Functions are in the order a control steps through them.
type Function uint8

const (
	// FuncIdle is a released pin: nothing holds it.
	FuncIdle Function = iota
	FuncOutLow
	FuncOutHigh
	FuncInPullUp
	FuncInPullDown
	FuncInFloat

	// functionCount is how many settable functions there are.
	functionCount
)

// Next is the function after f in the stepping order, wrapping round.
func (f Function) Next() Function { return (f + 1) % functionCount }

// Prev is the function before f in the stepping order, wrapping round.
func (f Function) Prev() Function { return (f + functionCount - 1) % functionCount }

func (f Function) String() string {
	switch f {
	case FuncOutLow:
		return "OUT LO"
	case FuncOutHigh:
		return "OUT HI"
	case FuncInPullUp:
		return "IN pu"
	case FuncInPullDown:
		return "IN pd"
	case FuncInFloat:
		return "IN"
	default:
		return "idle"
	}
}

// FunctionOf is the function a pin's state amounts to. An input whose pull is
// unknown counts as floating; a pin serving a bus or an unknown alternate
// function, and a pin nobody uses, count as idle.
func FunctionOf(p PinState) Function {
	switch p.Mode {
	case ModeOutput:
		if p.Level {
			return FuncOutHigh
		}
		return FuncOutLow
	case ModeInput:
		switch p.Pull {
		case gpio.PullUp:
			return FuncInPullUp
		case gpio.PullDown:
			return FuncInPullDown
		default:
			return FuncInFloat
		}
	default:
		return FuncIdle
	}
}

// ErrControlled is returned for a pin something other than cyberhud controls:
// cyberhud does not change it.
type ErrControlled struct {
	Pin   int
	Owner string
}

func (e ErrControlled) Error() string {
	return fmt.Sprintf("gpio: pin %d is controlled by %s", e.Pin, e.Owner)
}

// ErrNotManaged is returned for a pin that is not the user's: off the header,
// or the display panel's own.
var ErrNotManaged = errors.New("gpio: pin is not managed")

// ExternalOwner is a pin's Owner when something other than cyberhud is seen
// driving it but the kernel cannot say what: a program writing the GPIO
// registers directly.
const ExternalOwner = "ext"
