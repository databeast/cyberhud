package load

import "github.com/databeast/cyberhud/display/modeapi"

// Handler implements modeapi.Handler for the load mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act)
}

// HandleAction returns to the main menu on any Primary or Secondary action.
func HandleAction(a modeapi.Action) modeapi.Result {
	switch a {
	case modeapi.Primary, modeapi.Secondary:
		return modeapi.Result{Navigate: "menu"}
	}
	return modeapi.Result{}
}
