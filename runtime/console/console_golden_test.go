package console_test

import (
	"bufio"
	"errors"
	"image"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/internal/golden"
	"github.com/databeast/cyberhud/runtime/console"

	_ "github.com/databeast/cyberhud/display/modes/all"
)

// goldenCommands is every console request whose response bytes the
// architecture remediation must keep unchanged (Requirement 25.3). The order
// matters: the mode switches near the end change what later requests report.
var goldenCommands = []string{
	"status",
	"help",
	"help modes",
	"gpio status",
	"gpio pins",
	"gpio set 999 1",
	"stemma status",
	"display status",
	"display list",
	"display regions",
	"display geometry",
	"display screens",
	"display presets",
	"display modes",
	"display policy clock",
	"display policy main.0",
	"display policy nosuchregion.9",
	"display config main.0",
	"policy dump",
	"config dump",
	"clock",
	"display set main.0 dashboard",
	"display set main.0 nosuchmode",
	"display set nosuchregion.9 clock",
	"display next main.0",
	"display prev main.0",
	"display status",
	"display orientation main.0",
	"display layout",
	"freeze",
	"freeze nonsense",
	"freeze policy",
	"nosuchverb",
	"",
}

// newGoldenServer starts a console server over a live RegionManager with two
// regions, the way the daemon binds it, with every mode registered.
func newGoldenServer(t *testing.T) string {
	t.Helper()
	sockPath := filepath.Join(t.TempDir(), "cyberhudd_golden.sock")
	if runtime.GOOS == "windows" {
		sockPath = filepath.Join(t.TempDir(), "gold.sock")
	}

	vd, err := region.NewVirtualDisplay(image.Rect(0, 0, 320, 240))
	if err != nil {
		t.Fatalf("NewVirtualDisplay: %v", err)
	}
	rm, err := region.NewRegionManagerWithScreens(vd, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The daemon installs the registry as the validator (ActivatePanel), so an
	// unregistered mode is reported as unknown rather than not allowed.
	rm.SetModeValidator(displaymodes.IsKnownInstance)
	rm.SetModeFactory(func(id modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		inst, ok := displaymodes.GetInstance(string(id), env)
		if !ok {
			return nil, false
		}
		return inst, true
	})
	specs := []region.RegionSpec{
		{Name: "main", Controller: "st7789", Bounds: image.Rect(0, 0, 240, 240), Modes: []string{"clock", "dashboard", "menu"}, DefaultMode: "clock"},
		{Name: "aux", Controller: "st7735s", Bounds: image.Rect(240, 0, 320, 120), Modes: []string{"clock"}, DefaultMode: "clock"},
	}
	for _, spec := range specs {
		if err := rm.Allocate(spec); err != nil {
			t.Fatalf("Allocate %q: %v", spec.Name, err)
		}
	}

	modes := rm

	gm := gpiomgr.New()
	srv := console.New(sockPath, nil, gm, func() string { return "OK pin report\n  display_region=test" }, modes, nil, nil, nil, nil)
	if err := srv.Start(); err != nil {
		t.Fatalf("server start: %v", err)
	}
	t.Cleanup(func() {
		srv.Stop()
		_ = os.Remove(sockPath)
	})
	return sockPath
}

// TestConsoleGolden records the exact bytes the daemon sends for every request
// in goldenCommands, including the greeting and the bye line, so a later
// change to how responses are formatted fails here.
func TestConsoleGolden(t *testing.T) {
	sockPath := newGoldenServer(t)
	time.Sleep(20 * time.Millisecond)

	var out strings.Builder
	for _, cmd := range goldenCommands {
		out.WriteString("> " + cmd + "\n")
		out.WriteString(roundtripRaw(t, sockPath, cmd))
	}
	golden.Assert(t, filepath.Join("testdata", "golden", "console.txt"), []byte(out.String()))
}

// roundtripRaw sends cmd then quit on a fresh connection and returns every
// byte the server sent, greeting and bye included.
func roundtripRaw(t *testing.T, sockPath, cmd string) string {
	t.Helper()
	conn, err := net.DialTimeout("unix", sockPath, 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	if _, err := io.WriteString(conn, cmd+"\nquit\n"); err != nil {
		t.Fatalf("write %q: %v", cmd, err)
	}
	r := bufio.NewReader(conn)
	var b strings.Builder
	for {
		line, err := r.ReadString('\n')
		b.WriteString(line)
		if strings.TrimSpace(line) == "OK bye" {
			break
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			t.Fatalf("read after %q: %v", cmd, err)
		}
	}
	return b.String()
}
