package clock

import (
	"github.com/databeast/cyberhud/runtime/action"
)

// HandleAction processes joystick and button inputs for the clock mode. The
// clock has no input actions; input support is being redesigned.
func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	return action.Result{}
}
