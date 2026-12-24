package pager

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// actions are the pager's advertised actions, in priority order. A new
// sub-style takes effect on the next frame, which swaps the animation.
var actions = []action.Def{policykit.NextStyle}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	if id == policykit.NextStyle.ID {
		policy.NextSubstyle()
	}
}
