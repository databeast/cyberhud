package image

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// actions are the image mode's advertised actions, in priority order.
var actions = []action.Def{
	policykit.NextStyle,
	{ID: actNextImage, Label: "Next image"},
	{ID: actPrevImage, Label: "Previous image"},
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	case actNextImage:
		i.step(1)
	case actPrevImage:
		i.step(-1)
	}
}
