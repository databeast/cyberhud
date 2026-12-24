package thermal

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// actions are the thermal mode's advertised actions, in priority order.
var actions = []action.Def{policykit.NextStyle}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	if id == policykit.NextStyle.ID {
		policy.NextSubstyle()
	}
}
