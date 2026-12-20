package serial

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/modes/serial/source"
)

const actClear action.ID = "clear"

// actions are the serial monitor's advertised actions, in priority order.
var actions = []action.Def{{ID: actClear, Label: "Clear history"}}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	if id == actClear {
		source.Clear()
	}
}
