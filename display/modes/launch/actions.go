package launch

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/modes/launch/source"
)

const actClear action.ID = "clear"

// actions are the launch mode's advertised actions, in priority order.
var actions = []action.Def{{ID: actClear, Label: "Clear output"}}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	if id == actClear {
		source.Clear()
	}
}
