package tests_test

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
)

// TestEveryPanelDeclaresValidLabelledInputs holds every registered panel's
// inputs to the declaration rules: unique IDs and pins, and a label for a
// human configuring bindings.
func TestEveryPanelDeclaresValidLabelledInputs(t *testing.T) {
	for name, def := range panels.All() {
		if err := input.Validate(def.Inputs); err != nil {
			t.Errorf("panel %s: %v", name, err)
		}
		for _, in := range def.Inputs {
			if strings.TrimSpace(in.Label) == "" || in.Label == string(in.ID) {
				t.Errorf("panel %s: input %s has no descriptive label", name, in.ID)
			}
		}
	}
}

func TestValidateRejectsAPanelWithBadInputs(t *testing.T) {
	def, err := panels.Get("waveshare-1.3hat")
	if err != nil {
		t.Fatal(err)
	}
	def.Inputs = append(def.Inputs, input.Input{ID: input.Up, Label: "again", Pin: "GPIO2"})
	if err := def.Validate(); err == nil || !strings.Contains(err.Error(), "inputs") {
		t.Fatalf("Validate = %v, want an inputs error", err)
	}
}

func TestPinAssignmentsNameInputsByID(t *testing.T) {
	def, err := panels.Get("waveshare-1.3hat")
	if err != nil {
		t.Fatal(err)
	}
	labels := map[string]string{}
	for _, a := range def.PinAssignments() {
		labels[a.Label] = a.GPIO
	}
	if labels["input_ok"] != panels.GPIO13 || labels["input_but1"] != panels.GPIO21 {
		t.Fatalf("pin assignments = %v, want input_ok on GPIO13 and input_but1 on GPIO21", labels)
	}
}
