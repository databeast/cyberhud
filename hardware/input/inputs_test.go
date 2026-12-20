package input_test

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/input"
)

func TestValidateRejectsEmptyAndDuplicateIDsAndPins(t *testing.T) {
	for _, tc := range []struct {
		name   string
		inputs []input.Input
		want   string
	}{
		{"empty id", []input.Input{{Pin: "GPIO5"}}, "empty ID"},
		{"empty pin", []input.Input{{ID: input.OK}}, "empty pin"},
		{"duplicate id", []input.Input{{ID: input.OK, Pin: "GPIO5"}, {ID: "ok", Pin: "GPIO6"}}, "ID used twice"},
		{"duplicate pin", []input.Input{{ID: input.OK, Pin: "GPIO5"}, {ID: input.But1, Pin: "gpio5"}}, "used twice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := input.Validate(tc.inputs)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate = %v, want an error containing %q", err, tc.want)
			}
		})
	}
	if err := input.Validate([]input.Input{{ID: input.Up, Pin: "GPIO5"}, {ID: input.Down, Pin: "GPIO6"}}); err != nil {
		t.Fatalf("Validate of a valid list = %v", err)
	}
}

func TestNormalizeCanonicalisesIDsAndFillsLabels(t *testing.T) {
	got := input.Normalize([]input.Input{{ID: " ok ", Pin: " GPIO5 "}})
	want := input.Input{ID: input.OK, Label: "OK", Pin: "GPIO5"}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("Normalize = %+v, want [%+v]", got, want)
	}
}

func TestOverrideReplacesAndAddsPins(t *testing.T) {
	base := []input.Input{{ID: input.Up, Label: "Joystick up", Pin: "GPIO19"}}
	got := input.Override(base, map[input.ID]string{"up": "GPIO21", "BUT2": "GPIO6", "BUT1": "GPIO5", "OK": " "})
	want := []input.Input{
		{ID: input.Up, Label: "Joystick up", Pin: "GPIO21"},
		{ID: input.But1, Label: "BUT1", Pin: "GPIO5"},
		{ID: input.But2, Label: "BUT2", Pin: "GPIO6"},
	}
	if len(got) != len(want) {
		t.Fatalf("Override = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Override[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
	if base[0].Pin != "GPIO19" {
		t.Fatal("Override changed its input")
	}
}
