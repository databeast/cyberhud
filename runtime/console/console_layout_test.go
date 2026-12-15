package console_test

import (
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

// newLayoutTestServer starts a console server over one 480x800 screen named
// "main" with a single region showing the clock mode.
func newLayoutTestServer(t *testing.T) string {
	t.Helper()
	sockPath := filepath.Join(t.TempDir(), "cyberhudd_layout.sock")
	if runtime.GOOS == "windows" {
		sockPath = filepath.Join(t.TempDir(), "l.sock")
	}

	screens := []region.ScreenPosition{{Index: 0, Name: "main", Bounds: image.Rect(0, 0, 480, 800)}}
	vd, err := region.NewVirtualDisplayFromScreens(screens)
	if err != nil {
		t.Fatalf("NewVirtualDisplayFromScreens: %v", err)
	}
	rm := region.NewRegionManagerWithScreens(vd, screens)
	rm.SetModeFactory(func(id string, _ textlayout.TextHints) (region.ModeInstance, bool) {
		inst, ok := displaymodes.GetInstance(id)
		if !ok {
			return nil, false
		}
		return inst, true
	})
	err = rm.Allocate(region.RegionSpec{Name: "main", Bounds: vd.Bounds(), Modes: []string{"clock"}, DefaultMode: "clock"})
	if err != nil {
		t.Fatalf("Allocate: %v", err)
	}
	first, _ := rm.Region(0)
	if err := first.SetMode("clock"); err != nil {
		t.Fatalf("SetMode: %v", err)
	}

	modes := coordinator.NewState()
	modes.Bind(rm)

	scanner := source.New(nil, 0)
	gm := gpiomgr.New()
	srv := console.New(sockPath, func() *source.Scanner { return scanner }, gm, func() string { return "OK" }, modes, nil, nil, "")
	if err := srv.Start(); err != nil {
		t.Fatalf("server start: %v", err)
	}
	t.Cleanup(func() {
		srv.Stop()
		_ = os.Remove(sockPath)
	})
	time.Sleep(20 * time.Millisecond)
	return sockPath
}

func TestConsoleServer_DisplayScreens(t *testing.T) {
	sock := newLayoutTestServer(t)
	lines := sendAndDrain(t, sock, "display screens")
	if len(lines) != 2 || strings.TrimSpace(lines[1]) != "screen=main w=480 h=800" {
		t.Fatalf("got %q", lines)
	}
}

func TestConsoleServer_DisplayLayoutPreset(t *testing.T) {
	sock := newLayoutTestServer(t)

	lines := sendAndDrain(t, sock, "display layout main 2-horizontal")
	if len(lines) != 1 || lines[0] != "OK screen=main layout=2-horizontal" {
		t.Fatalf("layout response: %q", lines)
	}

	lines = sendAndDrain(t, sock, "display regions")
	if len(lines) != 3 {
		t.Fatalf("display regions: %q", lines)
	}
	if !strings.HasPrefix(lines[1], "main.0 mode=clock") {
		t.Errorf("first region should keep the clock mode: %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "main.1 mode= ") {
		t.Errorf("second region should have no mode: %q", lines[2])
	}

	lines = sendAndDrain(t, sock, "display geometry")
	if len(lines) != 4 || !strings.Contains(lines[3], "region=main.1") || !strings.Contains(lines[3], "x=240") || !strings.Contains(lines[3], "w=240") {
		t.Errorf("display geometry: %q", lines)
	}

	// A sliced region is addressed by its full ID.
	lines = sendAndDrain(t, sock, "display set main.1 clock")
	if len(lines) != 1 || lines[0] != "OK region=main.1 mode=clock" {
		t.Errorf("display set main.1: %q", lines)
	}
}

func TestConsoleServer_DisplayPresets(t *testing.T) {
	sock := newLayoutTestServer(t)
	lines := sendAndDrain(t, sock, "display presets")
	want := region.PresetNames()
	if len(lines) != len(want)+1 || lines[0] != "OK" {
		t.Fatalf("got %q", lines)
	}
	for i, name := range want {
		if strings.TrimSpace(lines[i+1]) != "preset="+name {
			t.Errorf("line %d = %q, want preset=%s", i+1, lines[i+1], name)
		}
	}
}

func TestConsoleServer_DisplayLayoutErrors(t *testing.T) {
	sock := newLayoutTestServer(t)
	for _, cmd := range []string{
		"display layout",
		"display layout main",
		"display layout main 5-spiral",
		"display layout nowhere 2-horizontal",
		"display screens extra",
	} {
		lines := sendAndDrain(t, sock, cmd)
		if len(lines) != 1 || !strings.HasPrefix(lines[0], "ERR ") {
			t.Errorf("%q: want one ERR line, got %q", cmd, lines)
		}
	}
	lines := sendAndDrain(t, sock, "display regions")
	if len(lines) != 2 || !strings.HasPrefix(lines[1], "main.0 ") {
		t.Errorf("layout changed after rejected commands: %q", lines)
	}
}
