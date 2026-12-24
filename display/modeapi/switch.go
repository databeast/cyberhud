package modeapi

import (
	"fmt"
	"time"
)

// SwitchCause says why a region's mode is being switched.
type SwitchCause uint8

const (
	CauseConsole     SwitchCause = iota // a console command (display set/next/prev)
	CauseInput                          // a mode's input handler navigated
	CauseBootstrap                      // the render loop activating a region's first mode
	CauseBootHandoff                    // the boot screen handing over once boot finished
	CauseShutdown                       // the host shutting down or rebooting
	CauseLayout                         // a layout replacement
	CauseMode                           // a mode driving other regions (cycle)
)

func (c SwitchCause) String() string {
	switch c {
	case CauseConsole:
		return "console"
	case CauseInput:
		return "input"
	case CauseBootstrap:
		return "bootstrap"
	case CauseBootHandoff:
		return "boot-handoff"
	case CauseShutdown:
		return "shutdown"
	case CauseLayout:
		return "layout"
	case CauseMode:
		return "mode"
	default:
		return fmt.Sprintf("cause(%d)", uint8(c))
	}
}

// SwitchErrKind classifies why a mode switch failed.
type SwitchErrKind uint8

const (
	ErrNoRegion    SwitchErrKind = iota + 1 // no region matches the reference
	ErrUnknownMode                          // no mode is registered under the ID
	ErrNotAllowed                           // the region may not show the mode
	ErrConstruct                            // the mode's constructor panicked
	ErrActivate                             // the mode's Activate panicked
	ErrSuperseded                           // a newer request replaced this one before it applied
	ErrLoopStopped                          // the render loop stopped before applying the request
)

func (k SwitchErrKind) String() string {
	switch k {
	case ErrNoRegion:
		return "no region"
	case ErrUnknownMode:
		return "unknown mode"
	case ErrNotAllowed:
		return "not allowed"
	case ErrConstruct:
		return "construction failed"
	case ErrActivate:
		return "activation failed"
	case ErrSuperseded:
		return "superseded"
	case ErrLoopStopped:
		return "render loop stopped"
	default:
		return fmt.Sprintf("kind(%d)", uint8(k))
	}
}

// SwitchError is the error of a failed mode switch.
type SwitchError struct {
	Region string
	Mode   ModeID
	Kind   SwitchErrKind
	Err    error // the underlying cause, if any
}

func (e *SwitchError) Error() string {
	msg := fmt.Sprintf("region %q: display mode %q: %s", e.Region, e.Mode, e.Kind)
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *SwitchError) Unwrap() error { return e.Err }

// TargetedSwitchRequester is implemented by a mode whose action can ask for
// another region of the layout to change mode, such as the menu sending a mode
// to a second screen. After invoking an action the input dispatcher calls
// TakeTargetedSwitch, and switches the named region (CauseInput, under that
// region's allowed-mode rules) when it returns true. TakeTargetedSwitch
// clears the request.
type TargetedSwitchRequester interface {
	TakeTargetedSwitch() (region string, mode ModeID, ok bool)
}

// SwitchRequester is implemented by a mode whose action can ask for its region
// to change mode, such as the menu's select. After invoking an action the input
// dispatcher calls TakeSwitch, and switches the region (CauseInput) when it
// returns true. TakeSwitch clears the request.
type SwitchRequester interface {
	TakeSwitch() (ModeID, bool)
}

// Successor is implemented by a mode that hands its region to another mode on
// its own, such as the boot screen once boot has finished. The render loop asks
// on every frame of a region it started with CauseBootstrap.
type Successor interface {
	// Next returns the mode to switch to, and true when it is time.
	Next(now time.Time) (ModeID, bool)
}
