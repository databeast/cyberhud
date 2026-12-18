package ui

import (
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/hardware/input"
)

func TestBuildInputMapper_JoyLeftMapsToActionLeft(t *testing.T) {
	mapper := BuildInputMapper(HasKey1 | HasKey2 | HasKey3 | HasJoyPress)
	ev := input.Event{Key: input.JoyLeft, Type: input.Press}
	got := mapper(ev)
	if got != modeapi.Left {
		t.Errorf("JoyLeft mapped to %v, want modeapi.Left", got)
	}
}

func TestBuildInputMapper_JoyRightMapsToActionRight(t *testing.T) {
	mapper := BuildInputMapper(HasKey1 | HasKey2 | HasKey3 | HasJoyPress)
	ev := input.Event{Key: input.JoyRight, Type: input.Press}
	got := mapper(ev)
	if got != modeapi.Right {
		t.Errorf("JoyRight mapped to %v, want modeapi.Right", got)
	}
}

func TestBuildInputMapper_ExistingMappingsUnchanged(t *testing.T) {
	mapper := BuildInputMapper(HasKey1 | HasKey2 | HasKey3 | HasJoyPress)

	tests := []struct {
		name string
		key  input.Key
		want modeapi.Action
	}{
		{"JoyUp maps to Up", input.JoyUp, modeapi.Up},
		{"JoyDown maps to Down", input.JoyDown, modeapi.Down},
		{"Key1 maps to Primary", input.Key1, modeapi.Primary},
		{"JoyPressed maps to Secondary", input.JoyPressed, modeapi.Secondary},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ev := input.Event{Key: tc.key, Type: input.Press}
			got := mapper(ev)
			if got != tc.want {
				t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}

func TestBuildInputMapper_UnwiredKeysMapToNone(t *testing.T) {
	mapper := BuildInputMapper(HasKey3)
	for _, k := range []input.Key{input.Key1, input.Key2, input.JoyPressed} {
		if got := mapper(input.Event{Key: k, Type: input.Press}); got != modeapi.None {
			t.Errorf("unwired key %v mapped to %v, want None", k, got)
		}
	}
	if got := mapper(input.Event{Key: input.Key3, Type: input.Press}); got != modeapi.Down {
		t.Errorf("wired Key3 mapped to %v, want Down", got)
	}
}

func TestBuildInputMapper_Key3MapsToDown(t *testing.T) {
	mapper := BuildInputMapper(HasKey1 | HasKey2 | HasKey3 | HasJoyPress)
	ev := input.Event{Key: input.Key3, Type: input.Press}
	got := mapper(ev)
	if got != modeapi.Down {
		t.Errorf("Key3 mapped to %v, want modeapi.Down", got)
	}
}
