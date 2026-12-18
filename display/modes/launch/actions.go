package launch

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modes/launch/source"
)

// Handler implements modeapi.Handler for the launch mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	switch act {
	case modeapi.Primary:
		return modeapi.Result{Navigate: "dashboard"}
	case modeapi.Secondary:
		source.Clear()
		return modeapi.Result{Dirty: true}
	}
	return modeapi.Result{}
}
