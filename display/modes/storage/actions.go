package storage

import (
	"github.com/databeast/cyberhud/display/modeapi"
)

// Handler implements modeapi.Handler for the storage display mode.
// Secondary navigates back to the menu.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	if act == modeapi.Secondary {
		return modeapi.Result{Navigate: "menu"}
	}
	return modeapi.Result{}
}
