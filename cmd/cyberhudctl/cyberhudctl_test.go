package main

import (
	"bufio"
	"bytes"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/databeast/cyberhud/internal/consoleproto"
)

// --- From: freeze_test.go ---
// (freeze-related tests removed: freeze is now a daemon-side protocol command)

// --- From: main_test.go ---

func TestProtocolCommand(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "status", args: []string{"status"}, want: "status"},
		{name: "stemma status", args: []string{"stemma", "status"}, want: "stemma status"},
		{name: "gpio status", args: []string{"gpio", "status"}, want: "gpio status"},
		{name: "gpio pins", args: []string{"gpio", "pins"}, want: "gpio pins"},
		{name: "gpio in", args: []string{"gpio", "in", "17"}, want: "gpio in 17"},
		{name: "gpio set", args: []string{"gpio", "set", "4", "1"}, want: "gpio set 4 1"},
		{name: "display status", args: []string{"display", "status"}, want: "display status"},
		{name: "display list", args: []string{"display", "list"}, want: "display list"},
		{name: "display modes", args: []string{"display", "modes"}, want: "display modes"},
		{name: "display set", args: []string{"display", "set", "1", "GPIO"}, want: "display set 1 gpio"},
		{name: "display next", args: []string{"display", "next", "0"}, want: "display next 0"},
		{name: "display prev", args: []string{"display", "prev", "2"}, want: "display prev 2"},
		{name: "ticker set", args: []string{"display", "ticker", "set", "hello", "world"}, want: "display ticker set hello world"},
		{name: "ticker policy query", args: []string{"display", "ticker"}, want: "display ticker"},
		{name: "ticker policy set", args: []string{"display", "ticker", "line_mode=clip", "direction=none", "auto_scroll_ms=0"}, want: "display ticker line_mode=clip direction=none auto_scroll_ms=0"},
		{name: "image clear", args: []string{"display", "image", "clear"}, want: "display image clear"},
		{name: "image policy query", args: []string{"display", "image"}, want: "display image"},
		{name: "image policy set", args: []string{"display", "image", "fit=truncate"}, want: "display image fit=truncate"},
		{name: "mode sub-command bad key accepted", args: []string{"display", "ticker", "foo=bar"}, want: "display ticker foo=bar"},
		{name: "unknown verb rejected", args: []string{"weather", "set", "city=Berlin"}, wantErr: true},
		{name: "help passthrough", args: []string{"help", "modes"}, want: "help modes"},
		{name: "display regions", args: []string{"display", "regions"}, want: "display regions"},
		{name: "display geometry", args: []string{"display", "geometry"}, want: "display geometry"},
		{name: "display geometry extra rejected", args: []string{"display", "geometry", "extra"}, wantErr: true},
		{name: "display policy by mode", args: []string{"display", "policy", "clock"}, want: "display policy clock"},
		{name: "display policy by region", args: []string{"display", "policy", "main.0"}, want: "display policy main.0"},
		{name: "freeze as protocol command", args: []string{"freeze"}, want: "freeze"},
		{name: "freeze policy", args: []string{"freeze", "policy"}, want: "freeze policy"},
		{name: "freeze bindings", args: []string{"freeze", "bindings"}, want: "freeze bindings"},
		{name: "input list", args: []string{"input", "list"}, want: "input list"},
		{name: "input actions", args: []string{"input", "actions"}, want: "input actions"},
		{name: "input bindings", args: []string{"input", "bindings"}, want: "input bindings"},
		{name: "input bind", args: []string{"input", "bind", "BUT1", "long", "global:pause"}, want: "input bind BUT1 long global:pause"},
		{name: "input bind short rejected", args: []string{"input", "bind", "BUT1", "long"}, wantErr: true},
		{name: "input unbind", args: []string{"input", "unbind", "BUT1", "long"}, want: "input unbind BUT1 long"},
		{name: "input timing query", args: []string{"input", "timing"}, want: "input timing"},
		{name: "input timing set", args: []string{"input", "timing", "long=800"}, want: "input timing long=800"},
		{name: "input unknown sub rejected", args: []string{"input", "nope"}, wantErr: true},
		{name: "input bare rejected", args: []string{"input"}, wantErr: true},
		{name: "policy dump", args: []string{"policy", "dump"}, want: "policy dump"},
		{name: "bad level", args: []string{"gpio", "set", "4", "9"}, wantErr: true},
		{name: "missing", args: nil, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := protocolCommand(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRun_StatusOK(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "status" {
			return []string{"OK stemma_devices=1 gpio_pins=3"}
		}
		if line == "pins" {
			return []string{"OK pin report", "  display_region=test"}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "status"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	if !strings.Contains(out.String(), "OK stemma_devices=1") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestRun_PinsOK(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "gpio pins" {
			return []string{"OK pin report", "  display_region=waveshare-1.3hat"}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "gpio", "pins"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	if !strings.Contains(out.String(), "OK pin report") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestRun_CommandError(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "gpio set 4 1" {
			return []string{"ERR GPIO4 set failed"}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "gpio", "set", "4", "1"}, &out, &errOut)
	if exit == 0 {
		t.Fatalf("expected non-zero exit, got 0")
	}
	if !strings.Contains(out.String(), "ERR GPIO4 set failed") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestRun_HelpModesPretty(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "help modes" {
			return []string{
				"OK",
				"  verb=image usage=\"image <set|policy|clear> ...\" summary=\"Manage externally supplied images and fit policy.\" mode_title=\"Image\" scope=any",
				"    option=fit type=string default=\"scale\" summary=\"How the image should fit the panel bounds.\"",
				"  verb=ticker usage=\"ticker <set|get|policy> ...\" summary=\"Manage externally supplied ticker text and policy.\" mode_title=\"Ticker\" scope=any",
				"    option=line_mode type=string default=\"truncate\" summary=\"How long lines are constrained to panel width.\"",
			}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "help", "modes"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q out=%q", exit, errOut.String(), out.String())
	}
	got := out.String()
	if !strings.Contains(got, "Mode Commands:") {
		t.Fatalf("expected pretty header, got %q", got)
	}
	if !strings.Contains(got, "- image") || !strings.Contains(got, "- ticker") {
		t.Fatalf("expected image and ticker entries, got %q", got)
	}
	if strings.Contains(got, "verb=image") {
		t.Fatalf("expected pretty output, got raw key-value line: %q", got)
	}
}

func TestFormatHelpModesFallback(t *testing.T) {
	resp := consoleproto.Response{OK: true, Head: "stemma_devices=1"}
	if got := formatHelpModes(consoleproto.ParseHelpModes(resp)); got != "" {
		t.Fatalf("formatHelpModes fallback expected empty, got %q", got)
	}
}

func TestFieldsQuoted(t *testing.T) {
	kv := consoleproto.Fields(`verb=image usage="image <set|policy|clear> ..." scope=any`)
	if kv["verb"] != "image" {
		t.Fatalf("verb=%q", kv["verb"])
	}
	if kv["usage"] != "image <set|policy|clear> ..." {
		t.Fatalf("usage=%q", kv["usage"])
	}
	if kv["scope"] != "any" {
		t.Fatalf("scope=%q", kv["scope"])
	}
}

func startFakeServer(t *testing.T, sock string, dispatch func(string) []string) func() {
	t.Helper()
	_ = os.Remove(sock)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = c.Write([]byte("OK cyberhud daemon ready\n"))
				sc := bufio.NewScanner(c)
				for sc.Scan() {
					line := strings.TrimSpace(sc.Text())
					if line == "" {
						continue
					}
					for _, resp := range dispatch(line) {
						_, _ = c.Write([]byte(resp + "\n"))
					}
					if line == "quit" || line == "exit" {
						_, _ = c.Write([]byte("OK bye\n"))
						return
					}
				}
			}(conn)
		}
	}()
	return func() {
		_ = ln.Close()
		<-done
	}
}

func testSocketPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	name := "console.sock"
	if runtime.GOOS == "windows" {
		// unix sockets in tests require a short path on Windows.
		name = "c.sock"
	}
	return filepath.Join(dir, name)
}

func TestRun_StyleSetWithFitnessNotes(t *testing.T) {
	// Simulate a daemon response that includes fitness note lines after a style-set.
	// The notes should be printed to stdout and NOT cause a non-zero exit code.
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if strings.HasPrefix(line, "display config") {
			return []string{
				"OK thermal substyle=graph font=auto refresh_ms=2000 warn_threshold=70 crit_threshold=90 show_border=false unit=C color_accent=thermal show_led=false show_refresh_bar=false",
				"note: style requires minimum width 200 but panel is 128",
				"note: style prefers 240×240 but panel is 128×64",
			}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "display", "config", "0", "substyle=graph"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d; notes should not cause non-zero exit; errOut=%q", exit, errOut.String())
	}

	got := out.String()
	if !strings.Contains(got, "OK thermal") {
		t.Fatalf("expected OK response in output, got %q", got)
	}
	if !strings.Contains(got, "note: style requires minimum width 200 but panel is 128") {
		t.Fatalf("expected first fitness note in output, got %q", got)
	}
	if !strings.Contains(got, "note: style prefers 240×240 but panel is 128×64") {
		t.Fatalf("expected second fitness note in output, got %q", got)
	}
}

func TestRun_StyleSetNoNotes(t *testing.T) {
	// When fitness is Full/Optimal, no note lines are included in the response.
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if strings.HasPrefix(line, "display config") {
			return []string{
				"OK clock substyle=odometer show_seconds=true time_format=24h",
			}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "display", "config", "0", "substyle=odometer"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}

	got := out.String()
	if !strings.Contains(got, "OK clock") {
		t.Fatalf("expected OK response, got %q", got)
	}
	if strings.Contains(got, "note:") {
		t.Fatalf("expected no fitness notes when Full/Optimal, got %q", got)
	}
}

func TestSendMultipleCommands_AllSucceed(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		switch line {
		case "display set main.0 attract_matrix":
			return []string{"OK region=main.0 mode=attract_matrix"}
		case "display config main.0 density=0.8":
			return []string{"OK attract_matrix density=0.8"}
		case "quit":
			return nil
		default:
			return []string{"ERR unknown command"}
		}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock,
		"display", "set", "main.0", "attract_matrix", ";",
		"display", "config", "main.0", "density=0.8"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "OK region=main.0 mode=attract_matrix") {
		t.Fatalf("missing first response: %q", got)
	}
	if !strings.Contains(got, "OK attract_matrix density=0.8") {
		t.Fatalf("missing second response: %q", got)
	}
}

// recorder records the commands a fake server receives, other than quit.
type recorder struct {
	mu   sync.Mutex
	cmds []string
}

func (r *recorder) record(line string) {
	if line == "quit" {
		return
	}
	r.mu.Lock()
	r.cmds = append(r.cmds, line)
	r.mu.Unlock()
}

func (r *recorder) got() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.cmds...)
}

func TestSendMultipleCommands_StopsOnError(t *testing.T) {
	sock := testSocketPath(t)
	var rec recorder
	stop := startFakeServer(t, sock, func(line string) []string {
		rec.record(line)
		switch line {
		case "display set main.0 attract_matrix":
			return []string{"OK region=main.0 mode=attract_matrix"}
		case "display set main.0 nonexistent":
			return []string{"ERR unknown mode \"nonexistent\""}
		case "display config main.0 density=0.8":
			return []string{"OK attract_matrix density=0.8"}
		case "quit":
			return nil
		default:
			return []string{"ERR unknown command"}
		}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock,
		"display", "set", "main.0", "attract_matrix", ";",
		"display", "set", "main.0", "nonexistent", ";",
		"display", "config", "main.0", "density=0.8"}, &out, &errOut)
	if exit != 1 {
		t.Fatalf("run() exit = %d, want 1", exit)
	}
	if !strings.Contains(out.String(), "OK region=main.0 mode=attract_matrix") {
		t.Fatalf("expected the first response, got %q", out.String())
	}
	if !strings.Contains(errOut.String(), "nonexistent") {
		t.Fatalf("expected the failure reported, got %q", errOut.String())
	}
	want := []string{"display set main.0 attract_matrix", "display set main.0 nonexistent"}
	if got := rec.got(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("sent %q, want %q (nothing after the failure)", got, want)
	}
}

func TestSendMultipleCommands_EmptyCmds(t *testing.T) {
	var out, errOut bytes.Buffer
	if exit := run([]string{"-socket", "/nonexistent.sock", ";"}, &out, &errOut); exit != 2 {
		t.Fatalf("run() exit = %d, want 2", exit)
	}
	if !strings.Contains(errOut.String(), "no commands") {
		t.Fatalf("expected 'no commands' error, got %q", errOut.String())
	}
}

func TestSendMultipleCommands_MultiLineResponse(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		switch line {
		case "display regions":
			return []string{
				"OK",
				"  region=main.0 mode=attract_matrix modes=attract_matrix,clock,ticker",
				"  region=left-aux.0 mode=clock modes=clock,ticker",
			}
		case "display set main.0 clock":
			return []string{"OK region=main.0 mode=clock"}
		case "quit":
			return nil
		default:
			return []string{"ERR unknown command"}
		}
	})
	defer stop()

	// A multi-line response is printed whole, and the next command's
	// response follows it.
	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "display", "regions", ";", "display", "set", "main.0", "clock"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	want := "OK\nregion=main.0 mode=attract_matrix modes=attract_matrix,clock,ticker\n" +
		"region=left-aux.0 mode=clock modes=clock,ticker\nOK region=main.0 mode=clock\n"
	if got := out.String(); got != want {
		t.Fatalf("output\n%q\nwant\n%q", got, want)
	}
}

func TestRun_DisplayRegions(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "display regions" {
			return []string{
				"OK",
				`  region=main.0 name="main" controller=st7789 mode=clock modes=clock,dashboard`,
				`  region=left-aux.0 name="left-aux" controller=st7735s mode=stemma modes=stemma,gpio`,
			}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "display", "regions"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "main.0") {
		t.Fatalf("expected region main.0 in output, got %q", got)
	}
	if !strings.Contains(got, "left-aux.0") {
		t.Fatalf("expected region left-aux.0 in output, got %q", got)
	}
}

func TestRun_DisplayGeometry(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "display geometry" {
			return []string{
				"OK",
				"  virtual w=320 h=240",
				`  region=main.0 index=0 name="main" x=0 y=0 w=240 h=240`,
				`  region=aux.0 index=1 name="aux" x=240 y=0 w=80 h=120`,
			}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "display", "geometry"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	got := out.String()
	for _, want := range []string{"virtual w=320 h=240", "region=main.0", "w=240 h=240", "region=aux.0", "x=240"} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in output, got %q", want, got)
		}
	}
}

func TestRun_PolicyDump(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "policy dump" {
			return []string{`OK {"attract_matrix":{"density":0.8},"clock":{}}`}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "raw", "policy", "dump"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "attract_matrix") {
		t.Fatalf("expected attract_matrix in policy dump output, got %q", got)
	}
}

func TestRun_FreezePolicyProtocol(t *testing.T) {
	sock := testSocketPath(t)
	stop := startFakeServer(t, sock, func(line string) []string {
		if line == "freeze policy" {
			return []string{"OK"}
		}
		return []string{"ERR unknown"}
	})
	defer stop()

	var out, errOut bytes.Buffer
	exit := run([]string{"-socket", sock, "raw", "freeze", "policy"}, &out, &errOut)
	if exit != 0 {
		t.Fatalf("run() exit = %d, errOut=%q", exit, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "OK") {
		t.Fatalf("expected OK in freeze policy output, got %q", got)
	}
}
