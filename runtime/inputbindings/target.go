// Package inputbindings maps a panel's inputs to the actions they invoke. A
// binding is the user's: it ties one gesture on one input to a target, which
// is a global action, an action of a named mode, or a slot in the active
// mode's action list. Panels know nothing of bindings, and modes know nothing
// of inputs; this package is the only place the two meet.
package inputbindings

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
)

// TargetKind says what a Target names.
type TargetKind uint8

const (
	// Global is an action the runtime offers (next mode, pause, ...).
	Global TargetKind = iota + 1
	// Mode is an action of one named mode, invoked only while that mode is
	// active.
	Mode
	// Slot is the Nth action of whichever mode is active when the gesture
	// occurs.
	Slot
	// Active is an action, by ID, of whichever mode is active when the
	// gesture occurs; nothing happens in a mode that does not advertise it.
	Active
)

// Target is what a binding invokes.
type Target struct {
	Kind TargetKind
	// ModeID is the mode, for a Mode target.
	ModeID string
	// Action is the global action, or the mode's action, by ID.
	Action action.ID
	// Index is the position in the active mode's action list, for a Slot
	// target.
	Index int
}

// The target text forms: "global:<action>", "active:<action>",
// "<mode>:<action>" and "modeAction[<n>]". "global" and "active" are read as
// these forms, never as mode IDs.
const (
	globalPrefix = "global:"
	activePrefix = "active:"
	slotPrefix   = "modeAction["
	slotSuffix   = "]"
)

// GlobalTarget is the target for the global action id.
func GlobalTarget(id action.ID) Target { return Target{Kind: Global, Action: id} }

// ModeTarget is the target for the action id of mode.
func ModeTarget(mode string, id action.ID) Target {
	return Target{Kind: Mode, ModeID: normalMode(mode), Action: id}
}

// SlotTarget is the target for the active mode's action at index.
func SlotTarget(index int) Target { return Target{Kind: Slot, Index: index} }

// ActiveTarget is the target for the action id of whichever mode is active.
func ActiveTarget(id action.ID) Target { return Target{Kind: Active, Action: id} }

// String is the target's text form, which ParseTarget reads back.
func (t Target) String() string {
	switch t.Kind {
	case Global:
		return globalPrefix + string(t.Action)
	case Active:
		return activePrefix + string(t.Action)
	case Mode:
		return t.ModeID + ":" + string(t.Action)
	case Slot:
		return slotPrefix + strconv.Itoa(t.Index) + slotSuffix
	}
	return ""
}

// ParseTarget reads a target's text form. It checks the form only; Validate
// checks that the action exists.
func ParseTarget(s string) (Target, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return Target{}, &BindError{Part: PartTarget, Reason: "empty"}
	case strings.HasPrefix(s, slotPrefix) && strings.HasSuffix(s, slotSuffix):
		n, err := strconv.Atoi(s[len(slotPrefix) : len(s)-len(slotSuffix)])
		if err != nil || n < 0 {
			return Target{}, &BindError{Part: PartSlot, Reason: fmt.Sprintf("%q is not modeAction[<n>] with n >= 0", s)}
		}
		return SlotTarget(n), nil
	case strings.HasPrefix(s, globalPrefix):
		id := strings.TrimSpace(s[len(globalPrefix):])
		if id == "" {
			return Target{}, &BindError{Part: PartAction, Reason: "empty global action"}
		}
		return GlobalTarget(action.ID(id)), nil
	case strings.HasPrefix(s, activePrefix):
		id := strings.TrimSpace(s[len(activePrefix):])
		if id == "" {
			return Target{}, &BindError{Part: PartAction, Reason: "empty action"}
		}
		return ActiveTarget(action.ID(id)), nil
	}
	mode, id, ok := strings.Cut(s, ":")
	mode, id = strings.TrimSpace(mode), strings.TrimSpace(id)
	if !ok || mode == "" || id == "" {
		return Target{}, &BindError{Part: PartTarget, Reason: fmt.Sprintf("%q is not global:<action>, active:<action>, <mode>:<action> or modeAction[<n>]", s)}
	}
	return ModeTarget(mode, action.ID(id)), nil
}

// The global actions.
const (
	ActionNext  action.ID = "next"
	ActionPrev  action.ID = "prev"
	ActionPause action.ID = "pause"
	// switchPrefix starts a "switch to <mode>" action: "switch:<mode>".
	switchPrefix = "switch:"
)

// SwitchAction is the global action that switches to mode.
func SwitchAction(mode string) action.ID { return action.ID(switchPrefix + normalMode(mode)) }

// SwitchMode is the mode a "switch:<mode>" global action names.
func SwitchMode(id action.ID) (string, bool) {
	mode, ok := strings.CutPrefix(string(id), switchPrefix)
	return mode, ok && mode != ""
}

// GlobalActions is every global action: next, previous and pause, then one
// "switch to" per registered mode in catalog order.
func GlobalActions() []action.Def {
	out := []action.Def{
		{ID: ActionNext, Label: "Next mode"},
		{ID: ActionPrev, Label: "Previous mode"},
		{ID: ActionPause, Label: "Pause / resume"},
	}
	for _, d := range catalog.Definitions() {
		out = append(out, action.Def{ID: SwitchAction(d.ID), Label: "Switch to " + d.Title})
	}
	return out
}

func normalMode(mode string) string { return strings.ToLower(strings.TrimSpace(mode)) }
