package gpio_control

import (
	"log"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// The gpio-control mode's actions. The cursor is clamped to the pin list by
// BuildView, so Invoke only moves it.
const (
	actToggle  action.ID = "toggle"
	actNextRow action.ID = "next_row"
	actPrevRow action.ID = "prev_row"
)

// actions are the gpio-control mode's advertised actions, in priority order.
var actions = []action.Def{
	{ID: actToggle, Label: "Toggle pin"},
	{ID: actNextRow, Label: "Next item"},
	{ID: actPrevRow, Label: "Previous item"},
	policykit.NextStyle,
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case actToggle:
		i.toggle()
	case actNextRow:
		i.cursor++
	case actPrevRow:
		i.cursor--
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	}
}

// toggle flips the output pin under the cursor; an input pin is left alone.
func (i *instance) toggle() {
	pins := i.pins()
	if i.cursor < 0 || i.cursor >= len(pins) || pins[i.cursor].Mode != gpiomgr.ModeOutput {
		return
	}
	if err := source.Toggle(i.mgr, pins[i.cursor]); err != nil {
		log.Printf("gpio-control: toggle GPIO%d: %v", pins[i.cursor].Number, err)
	}
}
