package menu

import (
	"log"
	"strings"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// The menu's actions. The cursor is clamped to the entries by BuildView, so
// Invoke only moves it. Selecting a mode entry records the destination mode,
// which the input dispatcher collects through modeapi.SwitchRequester and
// switches the region to. When several regions could show the mode, the list
// first becomes the region choice, and choosing another region records a
// request the dispatcher collects through modeapi.TargetedSwitchRequester.
// Selecting a power or service entry arms it; selecting it again within
// confirmWindow runs it.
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

// power runs a host power action, and service starts or stops a unit. Tests
// replace them.
var (
	power   = host.Power
	service = host.ControlUnit
)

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
		i.selectEntry()
	case actNextRow:
		i.cursor++
		i.disarm()
	case actPrevRow:
		i.cursor--
		i.disarm()
	case policykit.NextStyle.ID:
		i.endChoice()
		nextSubstyle()
		i.disarm()
	}
}

// selectEntry acts on the selected entry.
func (i *instance) selectEntry() {
	if i.cursor < 0 || i.cursor >= len(i.shown) {
		return
	}
	e := i.shown[i.cursor]
	switch {
	case e.Back:
		i.endChoice()
		return
	case e.Target != "":
		i.sendTo(e.Target)
		return
	case e.Mode != "":
		i.chooseMode(e.Mode)
		return
	case e.Unit != "" && e.Service == "":
		i.openUnit(e.Unit)
		return
	case !e.NeedsConfirm():
		return
	}
	now := i.Clock().Now()
	if i.armed != i.cursor || now.Sub(i.armedAt) > confirmWindow {
		i.armed, i.armedAt = i.cursor, now
		i.failed = source.NoNote
		return
	}
	i.armed = -1
	if err := i.run(e); err != nil {
		log.Printf("menu: %s failed: %v", e.Label, err)
		i.failed = source.Note{Row: i.cursor, Text: e.Failed}
		return
	}
	// A unit action done, the units list returns with the cursor on it.
	i.endChoice()
}

// openUnit swaps the services list for u's actions.
func (i *instance) openUnit(u host.Unit) {
	i.acting = u
	i.listCursor, i.listTop = i.cursor, i.topRow
	i.cursor, i.topRow = 0, 0
}

// chooseMode acts on a selected mode. With more than one region in the layout
// and more than one of them allowed to show the mode, the list becomes the
// region choice; otherwise the menu's own region switches to it.
func (i *instance) chooseMode(mode modeapi.ModeID) {
	layout := i.layout()
	if len(layout) < 2 || len(source.Targets(mode, layout)) < 2 {
		i.pending = mode
		return
	}
	i.choosing = mode
	i.listCursor, i.listTop = i.cursor, i.topRow
	i.cursor, i.topRow = 0, 0
}

// sendTo sends the mode being chosen to region: the menu's own region
// switches away from the menu, any other switches while the menu stays.
func (i *instance) sendTo(region string) {
	mode := i.choosing
	i.endChoice()
	if strings.EqualFold(region, i.here) {
		i.pending = mode
		return
	}
	i.sent = sendRequest{region: region, mode: mode}
}

// endChoice leaves a sub-list (the region choice or a unit's actions) and
// returns to the page's own list where it was.
func (i *instance) endChoice() {
	if i.choosing == "" && i.acting == "" {
		return
	}
	i.choosing, i.acting = "", ""
	i.cursor, i.topRow = i.listCursor, i.listTop
	i.disarm() // a prompt or failure report belongs to the list left behind
}

// TakeTargetedSwitch implements modeapi.TargetedSwitchRequester.
func (i *instance) TakeTargetedSwitch() (string, modeapi.ModeID, bool) {
	s := i.sent
	i.sent = sendRequest{}
	return s.region, s.mode, s.region != ""
}

// run carries out a confirmed entry's action. After a service action the
// unit states are read again at once, so the new state shows.
func (i *instance) run(e source.Entry) error {
	if e.Power != "" {
		return power(e.Power)
	}
	err := service(e.Unit, e.Service)
	i.services.Refresh()
	return err
}

// nextSubstyle steps the menu to its next sub-style, and from the last one
// back to the mode list, so the next style action alone reaches every page.
func nextSubstyle() {
	subs := menuRegistry.Substyles()
	if cur := policy.Get().Substyle; len(subs) > 0 && cur == subs[len(subs)-1] {
		policy.Update(func(p *source.Policy) { p.Substyle = "" })
		return
	}
	policy.NextSubstyle()
}
