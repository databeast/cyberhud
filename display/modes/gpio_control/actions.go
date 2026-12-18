package gpio_control

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// instanceHandler wraps the instance to implement modeapi.Handler with internal
// scroll state management.
type instanceHandler struct {
	inst *instance
}

func (h instanceHandler) HandleAction(act modeapi.Action) modeapi.Result {
	// Use the instance's internal cursor for accurate state.
	result := HandleAction(act, h.inst.cursor, 0)
	h.inst.cursor += result.CursorDelta
	return result
}

// Handler implements modeapi.Handler for GPIO control mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act, 0, 0)
}

// HandleAction processes user input for GPIO control.
func HandleAction(a modeapi.Action, cursor, itemCount int) modeapi.Result {
	if itemCount == 0 {
		return modeapi.Result{}
	}
	pins := source.CurrentSnapshot()
	switch a {
	case modeapi.Primary, modeapi.Secondary:
		if cursor >= 0 && cursor < len(pins) {
			if pins[cursor].Mode == gpiomgr.ModeOutput {
				_ = source.Toggle(pins[cursor])
				return modeapi.Result{Dirty: true}
			}
		}
		return modeapi.Result{Dirty: true}
	case modeapi.Up:
		if cursor > 0 {
			return modeapi.Result{CursorDelta: -1, Dirty: true}
		}
	case modeapi.Down:
		if cursor < itemCount-1 {
			return modeapi.Result{CursorDelta: +1, Dirty: true}
		}
	}
	return modeapi.Result{}
}
