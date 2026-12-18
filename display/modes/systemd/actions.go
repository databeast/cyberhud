package systemd

import "github.com/databeast/cyberhud/display/modeapi"

// Handler implements modeapi.Handler for the boot-progress view.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	switch act {
	case modeapi.Primary, modeapi.Secondary:
		return modeapi.Result{Navigate: "dashboard"}
	}
	return modeapi.Result{}
}
