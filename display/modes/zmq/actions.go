package zmq

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/modes/zmq/content"
)

const actClear action.ID = "clear"

// actions are the ZMQ monitor's advertised actions, in priority order.
var actions = []action.Def{{ID: actClear, Label: "Clear messages"}}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	if id == actClear {
		content.Clear()
	}
}
