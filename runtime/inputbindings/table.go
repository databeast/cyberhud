package inputbindings

import (
	"fmt"
	"slices"
	"strings"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/hardware/input"
)

// Key identifies one binding: one gesture on one input.
type Key struct {
	Input   input.ID
	Gesture input.Kind
}

// Table is one panel's bindings.
type Table map[Key]Target

// Clone is a copy of t.
func (t Table) Clone() Table {
	out := make(Table, len(t))
	for k, v := range t {
		out[k] = v
	}
	return out
}

// Armed is the gestures bound on each input, for the recognizer.
func (t Table) Armed() input.Armed {
	a := input.Armed{}
	for k := range t {
		a[k.Input] = append(a[k.Input], k.Gesture)
	}
	return a
}

// Keys is t's keys, sorted by input then gesture order.
func (t Table) Keys() []Key {
	keys := make([]Key, 0, len(t))
	for k := range t {
		keys = append(keys, k)
	}
	order := input.Kinds()
	slices.SortFunc(keys, func(a, b Key) int {
		if c := strings.Compare(string(a.Input), string(b.Input)); c != 0 {
			return c
		}
		return slices.Index(order, a.Gesture) - slices.Index(order, b.Gesture)
	})
	return keys
}

// The parts of a binding an error can name.
const (
	PartInput   = "input"
	PartGesture = "gesture"
	PartTarget  = "target"
	PartAction  = "action"
	PartMode    = "mode"
	PartSlot    = "slot"
)

// BindError is an invalid binding, naming the part that is wrong.
type BindError struct {
	Part   string
	Reason string
}

func (e *BindError) Error() string { return e.Part + ": " + e.Reason }

// Validate reports what is wrong with binding k to t on a panel with inputs:
// an input the panel lacks, an unknown gesture, an unknown global action,
// mode or mode action, or an active-mode action no mode advertises. A slot index past every mode's list is valid; it is
// resolved against whichever mode is active.
func Validate(inputs []input.Input, k Key, t Target) error {
	if !slices.ContainsFunc(inputs, func(in input.Input) bool { return in.ID == k.Input }) {
		return &BindError{Part: PartInput, Reason: fmt.Sprintf("panel has no input %q", k.Input)}
	}
	if !k.Gesture.Valid() {
		return &BindError{Part: PartGesture, Reason: fmt.Sprintf("%q is not one of %v", k.Gesture, input.Kinds())}
	}
	switch t.Kind {
	case Global:
		if mode, ok := SwitchMode(t.Action); ok {
			if _, known := catalog.Describe(mode); !known {
				return &BindError{Part: PartMode, Reason: fmt.Sprintf("unknown mode %q", mode)}
			}
			return nil
		}
		if t.Action != ActionNext && t.Action != ActionPrev && t.Action != ActionPause {
			return &BindError{Part: PartAction, Reason: fmt.Sprintf("unknown global action %q", t.Action)}
		}
	case Mode:
		if _, known := catalog.Describe(t.ModeID); !known {
			return &BindError{Part: PartMode, Reason: fmt.Sprintf("unknown mode %q", t.ModeID)}
		}
		if !slices.ContainsFunc(catalog.Actions(t.ModeID), func(d action.Def) bool { return d.ID == t.Action }) {
			return &BindError{Part: PartAction, Reason: fmt.Sprintf("mode %q has no action %q", t.ModeID, t.Action)}
		}
	case Slot:
		if t.Index < 0 {
			return &BindError{Part: PartSlot, Reason: "index must be >= 0"}
		}
	case Active:
		if !slices.ContainsFunc(catalog.AllActions(), func(d action.Def) bool { return d.ID == t.Action }) {
			return &BindError{Part: PartAction, Reason: fmt.Sprintf("no mode has action %q", t.Action)}
		}
	default:
		return &BindError{Part: PartTarget, Reason: "no target"}
	}
	return nil
}

// Baseline is the starting bindings for a panel's inputs, used when the
// config has none for the panel: UP and DOWN press switch to the previous and
// next mode, and every other input, in declaration order, presses the active
// mode's actions in order (modeAction[0], modeAction[1], ...).
func Baseline(inputs []input.Input) Table {
	t := Table{}
	slot := 0
	for _, in := range inputs {
		k := Key{Input: in.ID, Gesture: input.Press}
		switch in.ID {
		case input.Up:
			t[k] = GlobalTarget(ActionPrev)
		case input.Down:
			t[k] = GlobalTarget(ActionNext)
		default:
			t[k] = SlotTarget(slot)
			slot++
		}
	}
	return t
}

// FileTable is a Table as the config file stores it: input ID, then gesture,
// then the target's text form.
type FileTable map[string]map[string]string

// File is t in the config file's form.
func (t Table) File() FileTable {
	out := FileTable{}
	for k, v := range t {
		in := string(k.Input)
		if out[in] == nil {
			out[in] = map[string]string{}
		}
		out[in][string(k.Gesture)] = v.String()
	}
	return out
}

// FromFile reads the config file's bindings for a panel with inputs. Each
// invalid entry is skipped and reported, so one bad binding does not cost the
// rest.
func FromFile(inputs []input.Input, ft FileTable) (Table, []error) {
	t := Table{}
	var errs []error
	for in, gestures := range ft {
		for g, text := range gestures {
			k := Key{Input: input.ID(in).Normal(), Gesture: input.Kind(strings.ToLower(strings.TrimSpace(g)))}
			target, err := ParseTarget(text)
			if err == nil {
				err = Validate(inputs, k, target)
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("%s %s: %w", in, g, err))
				continue
			}
			t[k] = target
		}
	}
	return t, errs
}
