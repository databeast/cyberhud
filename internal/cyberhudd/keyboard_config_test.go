package cyberhudd

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/keyboard"
	"github.com/databeast/cyberhud/hardware/panels"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// writeTemp writes data to path and returns path.
func writeTemp(t *testing.T, path, data string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestKeyboardConfigFromFile(t *testing.T) {
	rc := resolveFile(t, `{"keyboard": {"enabled": true, "grab_on_start": true,
		"grab_chord": ["KEY_LEFTCTRL", "KEY_F12"], "keys": ["KEY_UP", "enter"]}}`)
	kb := rc.Keyboard
	if !kb.Enabled || !kb.GrabOnStart {
		t.Fatalf("keyboard = %+v, want enabled and grabbed at start", kb)
	}
	if !slices.Equal(kb.Chord, []keyboard.Code{29, 88}) || !slices.Equal(kb.Keys, []keyboard.Code{103, 28}) {
		t.Fatalf("chord %v keys %v", kb.Chord, kb.Keys)
	}
	if dump := rc.Dump(); !strings.Contains(dump, `"KEY_ENTER"`) || !strings.Contains(dump, `"grab_on_start": true`) {
		t.Fatalf("dump leaves out the keyboard:\n%s", dump)
	}
}

func TestKeyboardFlagWinsOverFile(t *testing.T) {
	path := t.TempDir() + "/c.json"
	cfg, err := loadConfig(writeTemp(t, path, `{"keyboard": {"enabled": false}}`))
	if err != nil {
		t.Fatal(err)
	}
	f := testFlags()
	on := true
	f.keyboard = &on
	rc, err := resolveConfig(f, map[string]bool{"keyboard": true}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !rc.Keyboard.Enabled {
		t.Fatal("the -keyboard flag did not win over the file")
	}
}

func TestKeyboardConfigRejectsUnknownKey(t *testing.T) {
	cfg, err := loadConfig(writeTemp(t, t.TempDir()+"/c.json", `{"keyboard": {"keys": ["KEY_NOPE"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resolveConfig(testFlags(), nil, cfg); err == nil || !strings.Contains(err.Error(), "keyboard.keys") {
		t.Fatalf("err = %v, want one naming keyboard.keys", err)
	}
}

func TestKeysAreInputsWithNoBaselineBinding(t *testing.T) {
	profile, err := panels.Get("waveshare-1.3hat")
	if err != nil {
		t.Fatal(err)
	}
	rc := resolveFile(t, `{"keyboard": {"enabled": true, "keys": ["KEY_ENTER"]},
		"bindings": {"waveshare-1.3hat": {"KEY_ENTER": {"press": "global:next"}}}}`)
	if got := storeInputs(rc, profile); len(got) != len(profile.Inputs)+1 || got[len(got)-1].ID != "KEY_ENTER" {
		t.Fatalf("store inputs = %v", got)
	}
	table := loadBindings(rc, profile)
	if target, ok := table[inputbindings.Key{Input: "KEY_ENTER", Gesture: "press"}]; !ok || target != inputbindings.GlobalTarget(inputbindings.ActionNext) {
		t.Fatalf("KEY_ENTER binding = %v, %v", target, ok)
	}

	noFile := resolveFile(t, `{"keyboard": {"enabled": true, "keys": ["KEY_ENTER"]}}`)
	for k := range loadBindings(noFile, profile) {
		if k.Input == "KEY_ENTER" {
			t.Fatalf("the starting bindings bind a key: %v", k)
		}
	}
}
