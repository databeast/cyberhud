package storage

import (
	"github.com/databeast/cyberhud/runtime/action"
)

// Handler implements action.Handler for the storage display mode.
// Secondary navigates back to the menu.
type Handler struct{}

func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	if act == action.Secondary {
		return action.Result{Navigate: "menu"}
	}
	return action.Result{}
}
