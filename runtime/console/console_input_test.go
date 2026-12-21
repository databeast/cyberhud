package console_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/internal/consoleproto"
	"github.com/databeast/cyberhud/runtime/console"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// inputControl is a console.InputControl over a real bindings store and a
// timing value.
type inputControl struct {
	*inputbindings.Store
	timing input.Timing
}

func (c *inputControl) Timing() input.Timing     { return c.timing }
func (c *inputControl) SetTiming(t input.Timing) { c.timing = t.Normal() }

var consoleInputs = []input.Input{
	{ID: input.Up, Label: "Joystick up", Pin: "GPIO19"},
	{ID: input.Down, Label: "Joystick down", Pin: "GPIO21"},
	{ID: input.OK, Label: "Joystick press", Pin: "GPIO26"},
}

// newInputServer starts a console with the input control for panel
// "test-panel" and, when configPath is set, a config file.
func newInputServer(t *testing.T, configPath string) (*inputControl, string) {
	t.Helper()
	sockPath := filepath.Join(t.TempDir(), "cyberhudd_test.sock")
	if runtime.GOOS == "windows" {
		sockPath = filepath.Join(t.TempDir(), "c.sock")
	}
	ic := &inputControl{
		Store:  inputbindings.NewStore("test-panel", consoleInputs, inputbindings.Baseline(consoleInputs), nil),
		timing: input.Timing{}.Normal(),
	}
	var cfg *console.ConfigFile
	if configPath != "" {
		cfg = console.NewConfigFile(configPath)
	}
	srv := console.New(sockPath, nil, nil, nil, nil, nil, nil, nil, cfg)
	srv.SetInputControl(ic)
	if err := srv.Start(); err != nil {
		t.Fatalf("server start: %v", err)
	}
	t.Cleanup(func() {
		srv.Stop()
		_ = os.Remove(sockPath)
	})
	return ic, sockPath
}

func send(t *testing.T, sock, cmd string) consoleproto.Response {
	t.Helper()
	resp, err := consoleproto.Roundtrip(sock, cmd, 2*time.Second)
	if err != nil {
		t.Fatalf("%s: %v", cmd, err)
	}
	return resp
}

func TestInputVerbListsInputsActionsAndBindings(t *testing.T) {
	_, sock := newInputServer(t, "")

	var list consoleproto.InputList
	if err := consoleproto.ParseJSON(send(t, sock, "input list"), &list); err != nil {
		t.Fatal(err)
	}
	if list.Panel != "test-panel" || len(list.Inputs) != 3 || list.Inputs[2].ID != "OK" || list.Inputs[2].Label != "Joystick press" {
		t.Fatalf("input list = %+v", list)
	}

	var acts consoleproto.InputActions
	if err := consoleproto.ParseJSON(send(t, sock, "input actions"), &acts); err != nil {
		t.Fatal(err)
	}
	targets := map[string]bool{}
	for _, a := range acts.Global {
		targets[a.Target] = true
	}
	for _, want := range []string{"global:next", "global:prev", "global:pause", "global:switch:menu"} {
		if !targets[want] {
			t.Errorf("input actions lacks %s", want)
		}
	}
	if len(acts.Slots) == 0 || acts.Slots[0].Target != "modeAction[0]" {
		t.Errorf("slots = %+v, want modeAction[0] first", acts.Slots)
	}
	nextStyle := 0
	for _, a := range acts.Active {
		switch a.Target {
		case "active:next_style":
			nextStyle++
		case "active:toggle":
			t.Errorf("active lists gpio-control's own toggle: %+v", acts.Active)
		}
	}
	if nextStyle != 1 {
		t.Errorf("active lists next_style %d times, want once: %+v", nextStyle, acts.Active)
	}

	var binds consoleproto.InputBindings
	if err := consoleproto.ParseJSON(send(t, sock, "input bindings"), &binds); err != nil {
		t.Fatal(err)
	}
	if len(binds.Bindings) != 3 || len(binds.Gestures) != 3 {
		t.Fatalf("input bindings = %+v, want the three baseline bindings and three gestures", binds)
	}
}

func TestInputBindUnbindAndErrors(t *testing.T) {
	ic, sock := newInputServer(t, "")

	if resp := send(t, sock, "input bind ok long global:pause"); !resp.OK {
		t.Fatalf("bind: %s", resp.Head)
	}
	if tg, ok := ic.Lookup(input.Gesture{Input: input.OK, Kind: input.LongPress}); !ok || tg != inputbindings.GlobalTarget(inputbindings.ActionPause) {
		t.Fatalf("binding not stored: %v %v", tg, ok)
	}
	for cmd, part := range map[string]string{
		"input bind BUT4 press global:next":  "input:",
		"input bind OK triple global:next":   "gesture:",
		"input bind OK press nosuchmode:go":  "mode:",
		"input bind OK press global:explode": "action:",
		"input bind OK press modeAction[x]":  "slot:",
	} {
		resp := send(t, sock, cmd)
		if resp.OK || !strings.HasPrefix(resp.Head, part) {
			t.Errorf("%s = %v %q, want ERR %s...", cmd, resp.OK, resp.Head, part)
		}
	}
	if resp := send(t, sock, "input unbind OK long"); !resp.OK {
		t.Fatalf("unbind: %s", resp.Head)
	}
	if resp := send(t, sock, "input unbind OK long"); resp.OK {
		t.Fatal("unbinding twice succeeded")
	}
}

func TestInputTimingQueryAndSet(t *testing.T) {
	_, sock := newInputServer(t, "")
	var got consoleproto.InputTiming
	if err := consoleproto.ParseJSON(send(t, sock, "input timing long=800 double=250"), &got); err != nil {
		t.Fatal(err)
	}
	if got.LongMS != 800 || got.DoubleMS != 250 {
		t.Fatalf("timing = %+v", got)
	}
	if resp := send(t, sock, "input timing long=fast"); resp.OK {
		t.Fatal("accepted a non-numeric time")
	}
}

func TestFreezeBindingsWritesThePanelEntryAndKeepsOthers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cyberhudd.json")
	if err := os.WriteFile(path, []byte(`{"bindings": {"other-panel": {"BUT1": {"press": "global:next"}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, sock := newInputServer(t, path)
	send(t, sock, "input bind OK long global:pause")
	if resp := send(t, sock, "freeze bindings"); !resp.OK {
		t.Fatalf("freeze bindings: %s", resp.Head)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Input    map[string]int                          `json:"input"`
		Bindings map[string]map[string]map[string]string `json:"bindings"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Bindings["other-panel"]["BUT1"]["press"] != "global:next" {
		t.Errorf("another panel's bindings were lost: %s", data)
	}
	if file.Bindings["test-panel"]["OK"]["long"] != "global:pause" || file.Bindings["test-panel"]["UP"]["press"] != "global:prev" {
		t.Errorf("running panel's bindings not saved: %s", data)
	}
	if file.Input["long_press_ms"] != 600 || file.Input["double_press_ms"] != 300 {
		t.Errorf("gesture timing not saved: %s", data)
	}
}

func TestInputVerbWithoutInputs(t *testing.T) {
	sockPath := filepath.Join(t.TempDir(), "c.sock")
	srv := console.New(sockPath, nil, nil, nil, nil, nil, nil, nil, nil)
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Stop)
	if resp := send(t, sockPath, "input bindings"); resp.OK {
		t.Fatal("input bindings succeeded with no input control")
	}
	if resp := send(t, sockPath, "input actions"); !resp.OK {
		t.Fatalf("input actions needs no panel: %s", resp.Head)
	}
}
