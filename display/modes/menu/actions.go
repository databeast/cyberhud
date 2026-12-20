package menu

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// The menu's actions. The cursor is clamped to the entries by BuildView, so
// Invoke only moves it. Selecting an entry switches the region to another
// mode, which a mode cannot do itself; it waits for mode-emitted events.
const (
	actNextRow action.ID = "next_row"
	actPrevRow action.ID = "prev_row"
)

// actions are the menu's advertised actions, in priority order.
var actions = []action.Def{
	{ID: actNextRow, Label: "Next entry"},
	{ID: actPrevRow, Label: "Previous entry"},
	policykit.NextStyle,
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case actNextRow:
		i.cursor++
	case actPrevRow:
		i.cursor--
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	}
}
