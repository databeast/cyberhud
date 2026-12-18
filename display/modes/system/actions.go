package system

import "github.com/databeast/cyberhud/display/modeapi"

// Handler implements modeapi.Handler for the system info mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act)
}

// HandleAction processes an action for the system info mode.
// Any Primary or Secondary action returns to the main menu.
func HandleAction(a modeapi.Action) modeapi.Result {
	switch a {
	case modeapi.Primary, modeapi.Secondary:
		return modeapi.Result{Navigate: "menu"}
	}
	return modeapi.Result{}
}
