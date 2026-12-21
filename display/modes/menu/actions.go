package menu

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modeapi"
)

// The menu's actions. The cursor is clamped to the entries by BuildView, so
// Invoke only moves it. Selecting an entry records the destination mode,
// which the input dispatcher collects through modeapi.SwitchRequester and
// switches the region to.
const (
	actNextRow action.ID = "next_row"
	actPrevRow action.ID = "prev_row"
	actSelect  action.ID = "select"
)

// actions are the menu's advertised actions, in priority order.
var actions = []action.Def{
	{ID: actSelect, Label: "Select"},
	{ID: actNextRow, Label: "Next item"},
	{ID: actPrevRow, Label: "Previous item"},
	policykit.NextStyle,
}

// TakeSwitch implements modeapi.SwitchRequester.
func (i *instance) TakeSwitch() (modeapi.ModeID, bool) {
	id := i.pending
	i.pending = ""
	return id, id != ""
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case actSelect:
		if i.cursor >= 0 && i.cursor < len(Destinations) {
			i.pending = modeapi.ModeID(Destinations[i.cursor])
		}
	case actNextRow:
		i.cursor++
	case actPrevRow:
		i.cursor--
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	}
}
