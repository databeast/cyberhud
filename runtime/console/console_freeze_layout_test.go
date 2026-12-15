package console_test

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/coordinator"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/runtime/console"
)

// newFreezeLayoutServer starts a console server over one 480x800 "main"
// screen showing clock, writing its config to configPath.
func newFreezeLayoutServer(t *testing.T, configPath string) string {
	t.Helper()
	sockPath := filepath.Join(t.TempDir(), "cyberhudd_freeze.sock")
	if runtime.GOOS == "windows" {
		sockPath = filepath.Join(t.TempDir(), "f.sock")
	}
	screens := []region.ScreenPosition{{Index: 0, Name: "main", Bounds: image.Rect(0, 0, 480, 800)}}
	vd, err := region.NewVirtualDisplayFromScreens(screens)
	if err != nil {
		t.Fatal(err)
	}
	rm := region.NewRegionManagerWithScreens(vd, screens)
	rm.SetModeFactory(func(id string, _ textlayout.TextHints) (region.ModeInstance, bool) {
		inst, ok := displaymodes.GetInstance(id)
		if !ok {
			return nil, false
		}
		return inst, true
	})
	if err := rm.Allocate(region.RegionSpec{Name: "default", Bounds: vd.Bounds(), Modes: []string{"clock"}, DefaultMode: "clock"}); err != nil {
		t.Fatal(err)
	}
	first, _ := rm.Region(0)
	if err := first.SetMode("clock"); err != nil {
		t.Fatal(err)
	}
	modes := coordinator.NewState()
	modes.Bind(rm)

	scanner := source.New(nil, 0)
	srv := console.New(sockPath, func() *source.Scanner { return scanner }, gpiomgr.New(), func() string { return "OK" }, modes, nil, nil, configPath)
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		srv.Stop()
		_ = os.Remove(sockPath)
	})
	time.Sleep(20 * time.Millisecond)
	return sockPath
}

// readDisplaySection returns the display object of a config file.
func readDisplaySection(t *testing.T, path string) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		t.Fatal(err)
	}
	display := map[string]json.RawMessage{}
	if raw, ok := top["display"]; ok {
		if err := json.Unmarshal(raw, &display); err != nil {
			t.Fatal(err)
		}
	}
	return display
}

func TestConsoleServer_FreezeLayout(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "cyberhudd.json")
	original := `{"socket": "/tmp/x.sock", "display": {"panel": "waveshare-1.3hat", "ppi": 200}}`
	if err := os.WriteFile(configPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	sock := newFreezeLayoutServer(t, configPath)

	// Nothing sliced: freeze writes no layout.
	if lines := sendAndDrain(t, sock, "freeze layout"); len(lines) != 1 || lines[0] != "OK" {
		t.Fatalf("freeze layout (unsliced): %q", lines)
	}
	if _, ok := readDisplaySection(t, configPath)["layout"]; ok {
		t.Error("unsliced panel: display.layout was written")
	}

	if lines := sendAndDrain(t, sock, "display layout main 2-vertical"); len(lines) != 1 || lines[0] != "OK screen=main layout=2-vertical" {
		t.Fatalf("display layout: %q", lines)
	}
	if lines := sendAndDrain(t, sock, "freeze layout"); len(lines) != 1 || lines[0] != "OK" {
		t.Fatalf("freeze layout: %q", lines)
	}

	display := readDisplaySection(t, configPath)
	if string(display["panel"]) != `"waveshare-1.3hat"` || string(display["ppi"]) != "200" {
		t.Errorf("other display keys were not kept: %v", display)
	}
	var layouts map[string][]region.SliceConfig
	if err := json.Unmarshal(display["layout"], &layouts); err != nil {
		t.Fatalf("display.layout: %v", err)
	}
	want := []region.SliceConfig{
		{X: 0, Y: 0, W: 480, H: 400, Mode: "clock"},
		{X: 0, Y: 400, W: 480, H: 400},
	}
	got := layouts["main"]
	if len(layouts) != 1 || len(got) != 2 || got[0].X != want[0].X || got[0].H != want[0].H || got[0].Mode != "clock" ||
		got[1].Y != 400 || got[1].H != 400 || got[1].Mode != "" || got[1].Modes != nil {
		t.Errorf("display.layout = %+v, want main: %+v", layouts, want)
	}
	if _, err := os.Stat(configPath + ".bak"); err != nil {
		t.Errorf("no backup written: %v", err)
	}
}

// "freeze all" is what the web UI's save button sends: it must save the mode
// a region of a sliced screen was set to, not only mode policies.
func TestConsoleServer_FreezeAllSavesRegionModes(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "cyberhudd.json")
	if err := os.WriteFile(configPath, []byte(`{"display": {"panel": "x"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	sock := newFreezeLayoutServer(t, configPath)

	if lines := sendAndDrain(t, sock, "display layout main 2-vertical"); len(lines) != 1 || lines[0] != "OK screen=main layout=2-vertical" {
		t.Fatalf("display layout: %q", lines)
	}
	if lines := sendAndDrain(t, sock, "display set main.1 clock"); len(lines) != 1 || lines[0] != "OK region=main.1 mode=clock" {
		t.Fatalf("display set: %q", lines)
	}
	if lines := sendAndDrain(t, sock, "freeze all"); len(lines) != 1 || lines[0] != "OK" {
		t.Fatalf("freeze all: %q", lines)
	}

	display := readDisplaySection(t, configPath)
	var layouts map[string][]region.SliceConfig
	if err := json.Unmarshal(display["layout"], &layouts); err != nil {
		t.Fatalf("display.layout: %v", err)
	}
	if got := layouts["main"]; len(got) != 2 || got[1].Mode != "clock" {
		t.Errorf("display.layout main = %+v, want main.1 in clock", got)
	}
	if string(display["panel"]) != `"x"` {
		t.Errorf("display.panel was not kept: %s", display["panel"])
	}
}

func TestConsoleServer_FreezeUsage(t *testing.T) {
	sock := newFreezeLayoutServer(t, filepath.Join(t.TempDir(), "c.json"))
	if lines := sendAndDrain(t, sock, "freeze layout extra"); len(lines) != 1 || lines[0] != "ERR usage: freeze [policy|layout|orientation|all]" {
		t.Errorf("got %q", lines)
	}
}
