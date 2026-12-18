package gpio

import "github.com/databeast/cyberhud/display/modeapi"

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

// Handler implements modeapi.Handler for the GPIO list mode.
// It processes logical UI input (Up, Down, Primary) for cursor navigation
// and mode switching.
//
// Framework pattern demonstrated: Action handler — a Handler struct implementing
// modeapi.Handler for logical UI input processing.
type Handler struct{}

// HandleAction delegates to the package-level HandleAction function.
func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act, 0, 0)
}

// HandleAction processes an action for the GPIO list mode.
// cursor is the current selection index; itemCount is len(BuildItems(...)).
//
// Framework pattern demonstrated: Action handler — logical UI input processing
// with cursor delta and navigation results.
func HandleAction(a modeapi.Action, cursor, itemCount int) modeapi.Result {
	switch a {
	case modeapi.Primary:
		return modeapi.Result{Navigate: "dashboard"}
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
