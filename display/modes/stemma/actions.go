package stemma

import "github.com/databeast/cyberhud/display/modeapi"

// Handler implements modeapi.Handler for the STEMMA list mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act, 0, 0)
}

// HandleAction processes an action for the STEMMA list mode.
// cursor is the current selection index; itemCount is the number of rows shown.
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
