package source

import (
	"fmt"
	"strings"

	displaymodes "github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/runtime/host"
)

// Entry is one line of the menu: the label it shows and what selecting it
// does. A mode entry switches the region to Mode. A unit entry (Unit without
// Service) opens that unit's actions. A power entry asks the host to Power,
// and a unit action applies Service to Unit, both after the user confirms.
type Entry struct {
	Label string
	Mode  modeapi.ModeID
	Power host.PowerAction

	Unit    host.Unit
	Service host.ServiceAction

	// Target is the region a target entry sends the chosen mode to, and Back
	// marks the entry that leaves a sub-list (the region choice, a unit's
	// actions) without acting.
	Target string
	Back   bool

	// Confirm is the label the entry shows while it waits for the confirming
	// press.
	Confirm string
	// Failed is the label the entry shows when its action failed.
	Failed string
}

// NeedsConfirm reports whether selecting the entry must be confirmed by a
// second press before it acts.
func (e Entry) NeedsConfirm() bool { return e.Power != "" || e.Service != "" }

// Entries returns the menu's mode entries: every registered mode the region
// allows (all of them when allowed is empty) except the menu itself, in the
// catalog's priority order, labelled with the mode's catalog title.
func Entries(allowed []string) []Entry {
	var out []Entry
	for _, def := range catalog.Definitions() {
		if def.ID == string(displaymodes.Menu) || !isAllowed(allowed, def.ID) {
			continue
		}
		out = append(out, Entry{Label: titleOf(def), Mode: modeapi.ModeID(def.ID)})
	}
	return out
}

// Targets returns the regions of the layout that may show mode, in layout
// order: the regions a chosen mode can be sent to. here is the menu's own
// region, and is among them when it allows mode.
func Targets(mode modeapi.ModeID, peers []modeapi.RegionInfo) []modeapi.RegionInfo {
	var out []modeapi.RegionInfo
	for _, p := range peers {
		if p.Allows(mode) {
			out = append(out, p)
		}
	}
	return out
}

// TargetEntries returns the region choice for a chosen mode: one entry per
// region in targets, then Back. The menu's own region (here) is marked; every
// other shows what it is showing now.
func TargetEntries(targets []modeapi.RegionInfo, here string) []Entry {
	out := make([]Entry, 0, len(targets)+1)
	for _, t := range targets {
		label := t.Name + ": " + modeTitle(t.Mode)
		if strings.EqualFold(t.Name, here) {
			label = t.Name + " (here)"
		}
		out = append(out, Entry{Label: label, Target: t.Name})
	}
	return append(out, Entry{Label: "Back", Back: true})
}

// modeTitle is the catalog title of the mode a region shows, or "nothing" for
// a region showing none.
func modeTitle(id modeapi.ModeID) string {
	if id == "" {
		return "nothing"
	}
	d, ok := catalog.Describe(string(id))
	if !ok {
		return string(id) // a mode with a factory but no catalog entry
	}
	return titleOf(d)
}

// titleOf is a mode's catalog title. Every mode declares one; a mode without
// is a registration bug, caught here rather than shown as a blank row.
func titleOf(d catalog.Definition) string {
	if d.Title == "" {
		panic(fmt.Sprintf("menu: mode %q is registered without a catalog title", d.ID))
	}
	return d.Title
}

// The sub-styles that list something other than the modes.
const (
	PowerSubstyle    = "power"
	ServicesSubstyle = "services"
)

// EntriesFor returns the entries a style of the given sub-style lists: the
// power entries for PowerSubstyle, the loaded services for ServicesSubstyle,
// and the allowed modes for any other.
func EntriesFor(substyle string, allowed []string, services []host.UnitStatus) []Entry {
	switch substyle {
	case PowerSubstyle:
		return PowerEntries()
	case ServicesSubstyle:
		return ServiceEntries(services)
	}
	return Entries(allowed)
}

// PowerEntries returns the power sub-style's entries.
func PowerEntries() []Entry {
	return []Entry{
		{Label: "Reboot", Power: host.Reboot, Confirm: "Reboot? Select again", Failed: "Reboot failed"},
		{Label: "Halt", Power: host.Halt, Confirm: "Halt? Select again", Failed: "Halt failed"},
		{Label: "Power off", Power: host.PowerOff, Confirm: "Power off? Select again", Failed: "Power off failed"},
	}
}

// ServiceEntries returns the services sub-style's entries: one row per loaded
// service, in the order given (sorted by name), showing only its state.
// Selecting a row opens that service's actions (UnitActionEntries).
func ServiceEntries(services []host.UnitStatus) []Entry {
	out := make([]Entry, 0, len(services))
	for _, s := range services {
		out = append(out, Entry{Label: unitName(s.Unit) + ": " + stateWord(s.State), Unit: s.Unit})
	}
	return out
}

// StateOf is u's state in services, or host.UnitUnknown when it is not
// listed (it was unloaded since the list was read).
func StateOf(u host.Unit, services []host.UnitStatus) host.UnitState {
	for _, s := range services {
		if s.Unit == u {
			return s.State
		}
	}
	return host.UnitUnknown
}

// unitName is how a unit is named on the panel: without the ".service"
// every row would repeat.
func unitName(u host.Unit) string { return strings.TrimSuffix(string(u), ".service") }

// UnitActionEntries returns the actions for one unit in state, then Back: Stop
// and Restart for a running unit, Start for any other. Each needs a
// confirming press.
func UnitActionEntries(u host.Unit, state host.UnitState) []Entry {
	var out []Entry
	if state.Running() {
		out = append(out,
			unitAction(u, host.ServiceStop, "Stop", "stop"),
			unitAction(u, host.ServiceRestart, "Restart", "restart"))
	} else {
		out = append(out, unitAction(u, host.ServiceStart, "Start", "start"))
	}
	return append(out, Entry{Label: "Back", Back: true})
}

// unitAction is the row that applies a to u: verb names it on the row and in
// its confirmation prompt, and word in its failure report.
func unitAction(u host.Unit, a host.ServiceAction, verb, word string) Entry {
	name := unitName(u)
	return Entry{
		Label:   verb + " " + name,
		Unit:    u,
		Service: a,
		Confirm: verb + " " + name + "? Select again",
		Failed:  name + ": " + word + " failed",
	}
}

// stateWord is how a unit's state reads on the panel.
func stateWord(s host.UnitState) string {
	switch {
	case s.Running():
		return "running"
	case s == host.UnitInactive:
		return "stopped"
	case s == host.UnitFailed:
		return "failed"
	case s == host.UnitUnknown || s == "":
		return "unknown"
	}
	return string(s)
}

func isAllowed(allowed []string, id string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, a := range allowed {
		if strings.EqualFold(strings.TrimSpace(a), id) {
			return true
		}
	}
	return false
}

// Labels returns the labels of entries, in order.
func Labels(entries []Entry) []string {
	labels := make([]string, len(entries))
	for i, e := range entries {
		labels[i] = e.Label
	}
	return labels
}
