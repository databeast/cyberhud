package gpio_control

import (
	"log"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// The gpio-control mode's actions. Every change applies at once.
const (
	actToggle       action.ID = "toggle"
	actNextFunction action.ID = "next_function"
	actPrevFunction action.ID = "prev_function"
	actRelease      action.ID = "release"
	actNextRow      action.ID = "next_row"
	actPrevRow      action.ID = "prev_row"
	actNextPage     action.ID = "next_page"
	actPrevPage     action.ID = "prev_page"
)

// actions are the gpio-control mode's advertised actions, in priority order.
// A panel's baseline bindings give its inputs the actions in this order, so a
// panel with few buttons gets the three that configure the header: toggle,
// move to the next pin, step its function.
var actions = []action.Def{
	{ID: actToggle, Label: "Toggle output"},
	{ID: actNextRow, Label: "Next item"},
	{ID: actNextFunction, Label: "Next pin function"},
	{ID: actPrevRow, Label: "Previous item"},
	{ID: actPrevFunction, Label: "Previous pin function"},
	{ID: actRelease, Label: "Release pin"},
	{ID: actNextPage, Label: "Next page"},
	{ID: actPrevPage, Label: "Previous page"},
	policykit.NextStyle,
	policykit.PrevStyle,
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	rows := source.Rows(i.pins())
	idx := source.CursorIndex(rows, i.cursorPin)
	switch id {
	case actNextRow:
		i.cursorPin = source.StepCursor(rows, i.cursorPin, 1)
	case actPrevRow:
		i.cursorPin = source.StepCursor(rows, i.cursorPin, -1)
	case actNextPage:
		i.cursorPin = source.StepPage(rows, i.cursorPin, pageRowsFor(i.hints), 1)
	case actPrevPage:
		i.cursorPin = source.StepPage(rows, i.cursorPin, pageRowsFor(i.hints), -1)
	case policykit.NextStyle.ID:
		policy.NextSubstyle()
	case policykit.PrevStyle.ID:
		policy.PrevSubstyle()
	case actToggle, actNextFunction, actPrevFunction, actRelease:
		if idx < 0 {
			return
		}
		r := rows[idx]
		i.cursorPin = r.Pin
		next, ok := r.Function, true
		switch id {
		case actToggle:
			// Toggle flips an output; anything else is left alone.
			switch r.Function {
			case gpiomgr.FuncOutHigh:
				next = gpiomgr.FuncOutLow
			case gpiomgr.FuncOutLow:
				next = gpiomgr.FuncOutHigh
			default:
				ok = false
			}
		case actNextFunction:
			next = r.Function.Next()
		case actPrevFunction:
			next = r.Function.Prev()
		case actRelease:
			next, ok = gpiomgr.FuncIdle, r.Function != gpiomgr.FuncIdle
		}
		if !ok {
			return
		}
		if err := source.Set(i.mgr, r.Pin, next); err != nil {
			log.Printf("gpio-control: GPIO%d to %s: %v", r.Pin, next, err)
		}
	}
}
