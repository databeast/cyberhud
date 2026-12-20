package input

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ID names an input by its place or kind on the hardware: a joystick
// direction, a face button. It never implies an action; what an input does is
// the user's binding.
type ID string

// The shared input vocabulary. A panel declares the ones its hardware has,
// and may declare an ID the vocabulary lacks.
const (
	Up    ID = "UP"
	Down  ID = "DOWN"
	Left  ID = "LEFT"
	Right ID = "RIGHT"
	OK    ID = "OK"
	But1  ID = "BUT1"
	But2  ID = "BUT2"
	But3  ID = "BUT3"
	But4  ID = "BUT4"
)

// Normal is the canonical form of an input ID: trimmed and upper case.
func (id ID) Normal() ID { return ID(strings.ToUpper(strings.TrimSpace(string(id)))) }

// Input is one physical control that a panel's hardware supplies.
type Input struct {
	ID ID
	// Label describes the control for a human configuring bindings, such as
	// "Joystick up" or "Button A".
	Label string
	// Pin is the GPIO the control is wired to, by name (see panels.GPIO5).
	Pin string
	// ActiveHigh is set for a control that reads high when pressed. The
	// usual button is pulled up and reads low when pressed.
	ActiveHigh bool
}

// Validate reports what is wrong with a panel's inputs: an empty ID or pin,
// or an ID or pin used twice.
func Validate(inputs []Input) error {
	var errs []error
	ids := map[ID]bool{}
	pins := map[string]bool{}
	for i, in := range inputs {
		id := in.ID.Normal()
		pin := strings.ToUpper(strings.TrimSpace(in.Pin))
		if id == "" {
			errs = append(errs, fmt.Errorf("input %d: empty ID", i))
		} else if ids[id] {
			errs = append(errs, fmt.Errorf("input %q: ID used twice", in.ID))
		}
		ids[id] = true
		if pin == "" {
			errs = append(errs, fmt.Errorf("input %q: empty pin", in.ID))
		} else if pins[pin] {
			errs = append(errs, fmt.Errorf("input %q: pin %s used twice", in.ID, in.Pin))
		}
		pins[pin] = true
	}
	return errors.Join(errs...)
}

// Normalize returns a copy of inputs with each ID in canonical form and an
// empty label replaced by the ID.
func Normalize(inputs []Input) []Input {
	if inputs == nil {
		return nil
	}
	out := make([]Input, len(inputs))
	for i, in := range inputs {
		in.ID = in.ID.Normal()
		in.Label = strings.TrimSpace(in.Label)
		if in.Label == "" {
			in.Label = string(in.ID)
		}
		in.Pin = strings.TrimSpace(in.Pin)
		out[i] = in
	}
	return out
}

// Override returns inputs with pins replaced or added from pins, keyed by
// input ID (the config's display.inputs). An ID the list lacks is added at
// the end, labelled with its ID, in the order of ids so the result is
// deterministic. An empty pin is ignored.
func Override(inputs []Input, pins map[ID]string) []Input {
	out := Normalize(inputs)
	if len(pins) == 0 {
		return out
	}
	norm := make(map[ID]string, len(pins))
	var added []ID
	for id, pin := range pins {
		id = id.Normal()
		if pin = strings.TrimSpace(pin); id == "" || pin == "" {
			continue
		}
		norm[id] = pin
	}
	for i := range out {
		if pin, ok := norm[out[i].ID]; ok {
			out[i].Pin = pin
			delete(norm, out[i].ID)
		}
	}
	for id := range norm {
		added = append(added, id)
	}
	slices.Sort(added)
	for _, id := range added {
		out = append(out, Input{ID: id, Label: string(id), Pin: norm[id]})
	}
	return out
}
