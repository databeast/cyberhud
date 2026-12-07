package load

import "github.com/databeast/cyberhud/runtime/action"

// Handler implements action.Handler for the load mode.
type Handler struct{}

func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	return HandleAction(act)
}

// HandleAction returns to the main menu on any Primary or Secondary action.
func HandleAction(a action.Action) action.Result {
	switch a {
	case action.Primary, action.Secondary:
		return action.Result{Navigate: "menu"}
	}
	return action.Result{}
}
