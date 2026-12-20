package cyberhudd

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

func resolveFile(t *testing.T, data string) ResolvedConfig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cyberhudd.json")
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	rc, err := resolveConfig(testFlags(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return rc
}

func TestLoadBindingsFallsBackToTheBaseline(t *testing.T) {
	profile, err := panels.Get("waveshare-1.3hat")
	if err != nil {
		t.Fatal(err)
	}
	rc := resolveFile(t, `{"bindings": {"some-other-panel": {"OK": {"press": "global:next"}}}}`)
	got := loadBindings(rc, profile)
	want := inputbindings.Baseline(profile.Inputs)
	if len(got) != len(want) {
		t.Fatalf("bindings = %v, want the baseline %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("binding %v = %v, want %v", k, got[k], v)
		}
	}
}

func TestLoadBindingsReadsThePanelEntryAndSkipsInvalid(t *testing.T) {
	profile, err := panels.Get("waveshare-1.3hat")
	if err != nil {
		t.Fatal(err)
	}
	rc := resolveFile(t, `{"bindings": {"Waveshare-1.3HAT": {
		"OK":   {"press": "global:pause", "double": "global:switch:clock"},
		"BUT1": {"press": "nosuchmode:go"}
	}}}`)
	got := loadBindings(rc, profile)
	want := inputbindings.Table{
		{Input: input.OK, Gesture: input.Press}:       inputbindings.GlobalTarget(inputbindings.ActionPause),
		{Input: input.OK, Gesture: input.DoublePress}: inputbindings.GlobalTarget(inputbindings.SwitchAction("clock")),
	}
	if len(got) != len(want) {
		t.Fatalf("bindings = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("binding %v = %v, want %v", k, got[k], v)
		}
	}
}

func TestResolveConfigReadsTimingAndInputPins(t *testing.T) {
	rc := resolveFile(t, `{"input": {"long_press_ms": 800}, "display": {"inputs": {"up": "GPIO4"}}}`)
	if rc.Timing.Long != 800*time.Millisecond || rc.Timing.Double != 0 {
		t.Fatalf("timing = %+v", rc.Timing)
	}
	if rc.Display.Inputs[input.Up] != "GPIO4" {
		t.Fatalf("display.inputs = %v, want UP normalised", rc.Display.Inputs)
	}
}

func TestInputsFlagWinsOverTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cyberhudd.json")
	if err := os.WriteFile(path, []byte(`{"display": {"inputs": {"UP": "GPIO4"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	f := testFlags()
	*f.inputs = "but1=GPIO5, OK=GPIO6"
	rc, err := resolveConfig(f, map[string]bool{"inputs": true}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(rc.Display.Inputs) != 2 || rc.Display.Inputs[input.But1] != "GPIO5" || rc.Display.Inputs[input.OK] != "GPIO6" {
		t.Fatalf("inputs = %v, want the flag's", rc.Display.Inputs)
	}
	*f.inputs = "BUT1"
	if _, err := resolveConfig(f, nil, nil); err == nil {
		t.Fatal("accepted -inputs without =PIN")
	}
}

func TestUnknownConfigKeysDoesNotWalkBindingsOrInputs(t *testing.T) {
	data := []byte(`{"bindings": {"p": {"UP": {"press": "global:next"}}},
		"input": {"long_press_ms": 1, "long_pres_ms": 2},
		"display": {"inputs": {"ANYTHING": "GPIO1"}}}`)
	got := unknownConfigKeys(data)
	if want := []string{"input.long_pres_ms"}; !slices.Equal(got, want) {
		t.Fatalf("unknownConfigKeys = %v, want %v", got, want)
	}
}
