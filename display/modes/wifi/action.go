package wifi

import (
	"github.com/databeast/cyberhud/runtime/action"
)

// Handler implements action.Handler for the WiFi mode.
//
// Framework pattern demonstrated: command handling — input action dispatch with
// policy mutation under write lock and dirty signaling for immediate redraw.
type Handler struct{}

// HandleAction processes joystick and button inputs for the WiFi mode.
// Primary navigates to menu; Secondary forces a refresh.
//
// Framework pattern demonstrated: command handling — action handler dispatching
// to policy-mutating helpers with dirty signaling for immediate redraw.
func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	switch act {
	case action.Primary:
		return action.Result{Navigate: "menu"}
	case action.Secondary:
		return action.Result{Refresh: true, Dirty: true}
	default:
		return action.Result{}
	}
}
