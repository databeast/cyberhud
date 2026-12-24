package mqtt

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/displaymodes/mqtt/content"
)

const actClear action.ID = "clear"

// actions are the MQTT monitor's advertised actions, in priority order.
var actions = []action.Def{{ID: actClear, Label: "Clear"}}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	if id == actClear {
		content.Clear()
	}
}
