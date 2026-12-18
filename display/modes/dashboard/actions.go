package dashboard

import "github.com/databeast/cyberhud/display/modeapi"

// Handler implements modeapi.Handler for the dashboard mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act)
}

// HandleAction processes an action for the dashboard mode.
func HandleAction(a modeapi.Action) modeapi.Result {
	switch a {
	case modeapi.Primary:
		return modeapi.Result{Navigate: "menu"}
	case modeapi.Secondary:
		return modeapi.Result{Refresh: true, Dirty: true}
	}
	return modeapi.Result{}
}
