package gpio

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// The gpio mode's actions: page a list too long for the panel by hand, hold
// it on its page, and switch views.
const (
	actNextPage action.ID = "next_page"
	actPrevPage action.ID = "prev_page"
	actHoldPage action.ID = "hold_page"
)

// actions are the gpio mode's advertised actions, in priority order. A
// panel's baseline bindings give its inputs the actions in this order, so a
// panel with few buttons gets the page turn and the view switch first.
var actions = []action.Def{
	{ID: actNextPage, Label: "Next page"},
	policykit.NextStyle,
	{ID: actPrevPage, Label: "Previous page"},
	{ID: actHoldPage, Label: "Hold page"},
	policykit.PrevStyle,
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case actNextPage:
		i.pager.Step(1, i.Clock().Now())
	case actPrevPage:
		i.pager.Step(-1, i.Clock().Now())
	case actHoldPage:
		i.pager.ToggleHold(i.Clock().Now())
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	case policykit.PrevStyle.ID:
		policy.PrevSubstyle()
	}
}
