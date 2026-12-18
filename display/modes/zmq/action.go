package zmq

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modes/zmq/content"
)

// Handler implements the modeapi.Handler interface for the ZMQ display mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return HandleAction(act, 0, 0)
}

// HandleAction supports scrolling through ZMQ message history and returning home.
func HandleAction(a modeapi.Action, cursor, itemCount int) modeapi.Result {
	if itemCount == 0 {
		return modeapi.Result{}
	}
	switch a {
	case modeapi.Primary:
		return modeapi.Result{Navigate: "dashboard"}
	case modeapi.Secondary:
		content.Clear()
		return modeapi.Result{Dirty: true}
	case modeapi.Up:
		if cursor > 0 {
			return modeapi.Result{CursorDelta: -1, Dirty: true}
		}
	case modeapi.Down:
		if cursor < itemCount-1 {
			return modeapi.Result{CursorDelta: +1, Dirty: true}
		}
	}
	return modeapi.Result{}
}
