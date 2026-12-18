package menu

import "github.com/databeast/cyberhud/display/modeapi"

// Handler implements modeapi.Handler for the menu mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act, 0, 0)
}

// HandleAction processes an action for the menu mode.
// cursor is the current selection index; itemCount is len(Items()).
func HandleAction(a modeapi.Action, cursor, itemCount int) modeapi.Result {
	switch a {
	case modeapi.Up:
		if cursor > 0 {
			return modeapi.Result{CursorDelta: -1, Dirty: true}
		}
	case modeapi.Down:
		if cursor < itemCount-1 {
			return modeapi.Result{CursorDelta: +1, Dirty: true}
		}
	case modeapi.Primary, modeapi.Secondary:
		if cursor >= 0 && cursor < len(Destinations) {
			return modeapi.Result{Navigate: Destinations[cursor]}
		}
	}
	return modeapi.Result{}
}
