package wifi

import (
	"github.com/databeast/cyberhud/display/modeapi"
)

// Handler implements modeapi.Handler for the WiFi mode.
//
// Framework pattern demonstrated: command handling — input action dispatch with
// policy mutation under write lock and dirty signaling for immediate redraw.
type Handler struct{}

// HandleAction processes joystick and button inputs for the WiFi mode.
// Primary navigates to menu; Secondary forces a refresh.
//
// Framework pattern demonstrated: command handling — action handler dispatching
// to policy-mutating helpers with dirty signaling for immediate redraw.
func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	switch act {
	case modeapi.Primary:
		return modeapi.Result{Navigate: "menu"}
	case modeapi.Secondary:
		return modeapi.Result{Refresh: true, Dirty: true}
	default:
		return modeapi.Result{}
	}
}
