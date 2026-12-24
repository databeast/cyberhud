package power

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// actions are the power mode's advertised actions: switching between the
// overview and the battery, rails, events and usb views.
var actions = []action.Def{
	policykit.NextStyle,
	policykit.PrevStyle,
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	case policykit.PrevStyle.ID:
		policy.PrevSubstyle()
	}
}
