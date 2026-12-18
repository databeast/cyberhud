package schedule

import (
	"github.com/databeast/cyberhud/display/modeapi"
)

// Handler implements modeapi.Handler for the schedule mode.
//
// Schedule is a status view, not a navigable list: the only input it responds to
// is Primary (return to the dashboard). It never moves a cursor, so BuildView
// leaves Cursor unset and the view renders as a centered block.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	switch act {
	case modeapi.Primary:
		return modeapi.Result{Navigate: "dashboard"}
	default:
		return modeapi.Result{}
	}
}
