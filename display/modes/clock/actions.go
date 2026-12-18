package clock

import (
	"github.com/databeast/cyberhud/display/modeapi"
)

// HandleAction processes joystick and button inputs for the clock mode. The
// clock has no input actions; input support is being redesigned.
func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return modeapi.Result{}
}
