package usb

import (
	"github.com/databeast/cyberhud/display/modeapi"
)

// Handler implements modeapi.Handler for USB bench mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	switch act {
	case modeapi.Primary:
		return modeapi.Result{Navigate: "dashboard"}
	}
	return modeapi.Result{}
}
