package gpio

import "github.com/databeast/cyberhud/display/action"

// The gpio mode's actions. The cursor is clamped to the pin list by
// BuildView, so Invoke only moves it.
const (
	actNextRow action.ID = "next_row"
	actPrevRow action.ID = "prev_row"
)

// actions are the gpio mode's advertised actions, in priority order.
var actions = []action.Def{
	{ID: actNextRow, Label: "Next item"},
	{ID: actPrevRow, Label: "Previous item"},
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case actNextRow:
		i.cursor++
	case actPrevRow:
		i.cursor--
	}
}
