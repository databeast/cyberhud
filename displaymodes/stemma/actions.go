package stemma

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// actions are the stemma mode's advertised actions, in priority order.
var actions = []action.Def{policykit.NextStyle, policykit.PrevStyle}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	case policykit.PrevStyle.ID:
		policy.PrevSubstyle()
	}
}
