package launch

import (
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/runtime/action"
)

// Handler implements action.Handler for the launch mode.
type Handler struct{}

func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	switch act {
	case action.Primary:
		return action.Result{Navigate: "dashboard"}
	case action.Secondary:
		source.Clear()
		return action.Result{Dirty: true}
	}
	return action.Result{}
}
