package source

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSplit(t *testing.T) {
	cases := []struct {
		in   string
		want []string
		err  bool
	}{
		{in: "/bin/ls", want: []string{"/bin/ls"}},
		{in: "  /bin/ls   -l  -a ", want: []string{"/bin/ls", "-l", "-a"}},
		{in: `echo "hello world" 'a b'`, want: []string{"echo", "hello world", "a b"}},
		{in: `echo "say \"hi\""`, want: []string{"echo", `say "hi"`}},
		{in: `echo a\ b`, want: []string{"echo", "a b"}},
		{in: `echo ""`, want: []string{"echo", ""}},
		{in: `echo "open`, err: true},
		{in: `echo trailing\`, err: true},
		{in: "", want: nil},
	}
	for _, c := range cases {
		got, err := Split(c.in)
		if (err != nil) != c.err {
			t.Errorf("Split(%q) err = %v, want err=%t", c.in, err, c.err)
			continue
		}
		if !c.err && !reflect.DeepEqual(got, c.want) {
			t.Errorf("Split(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitize(t *testing.T) {
	cases := map[string]string{
		"plain text":                  "plain text",
		"\x1b[31mred\x1b[0m done":     "red done",
		"\x1b]0;title\x07after":       "after",
		"tab\there":                   "tab    here",
		"caf\u00e9":                   "caf?",
		"progress 10%\rprogress 100%": "progress 100%",
		"line\r":                      "line",
		"bell\x07 ring":               "bell ring",
		"\x1b[2K\x1b[1Gcleared":       "cleared",
	}
	for in, want := range cases {
		if got := Sanitize(in); got != want {
			t.Errorf("Sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}

// waitFor polls until cond holds or the deadline passes.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s; snapshot: %+v", what, SnapshotNow())
}

// commandPolicy is the default policy running cmd. SetPolicy takes a
// normalized policy, so tests start from the default rather than a literal
// whose zero MaxLines would keep no output.
func commandPolicy(cmd string) Policy {
	p := DefaultPolicy()
	p.Command = cmd
	return p
}

func texts(s Snapshot) []string {
	out := make([]string, len(s.Lines))
	for i, l := range s.Lines {
		out[i] = l.Text
	}
	return out
}

func TestRunCapturesStdoutStderrAndExit(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	SetPolicy(commandPolicy(`/bin/sh -c 'echo out1; echo err1 >&2; exit 3'`))
	Activate()

	waitFor(t, "exit status", func() bool {
		s := SnapshotNow()
		return !s.Running && len(s.Lines) >= 3
	})
	s := SnapshotNow()
	kinds := map[string]Kind{}
	for _, l := range s.Lines {
		kinds[l.Text] = l.Kind
	}
	if kinds["out1"] != KindOut || kinds["err1"] != KindErr || kinds["[exit 3]"] != KindStatus {
		t.Errorf("unexpected lines: %+v", s.Lines)
	}
}

func TestDeactivateStopsProcessAndClears(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	SetPolicy(commandPolicy(`/bin/sh -c 'echo started; sleep 60'`))
	Activate()
	waitFor(t, "output", func() bool { return len(SnapshotNow().Lines) == 1 })
	if !SnapshotNow().Running {
		t.Fatal("process should be running while active")
	}
	Deactivate()
	s := SnapshotNow()
	if s.Running || len(s.Lines) != 0 {
		t.Errorf("after Deactivate: running=%t lines=%d", s.Running, len(s.Lines))
	}
}

func TestNoCommandRunsNothing(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	Activate()
	if s := SnapshotNow(); s.Running || len(s.Lines) != 0 {
		t.Errorf("empty command should do nothing: %+v", s)
	}
}

func TestStartFailureIsReported(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	SetPolicy(commandPolicy("/nonexistent/launch-test-binary"))
	Activate()
	waitFor(t, "failure line", func() bool { return len(SnapshotNow().Lines) == 1 })
	if got := texts(SnapshotNow())[0]; !strings.HasPrefix(got, "[failed:") {
		t.Errorf("status = %q", got)
	}
}

func TestRestartOnExit(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	p := commandPolicy(`/bin/sh -c 'echo again'`)
	p.OnExit, p.Restart = OnExitRestart, 20*time.Millisecond
	SetPolicy(p)
	Activate()
	waitFor(t, "second run", func() bool {
		n := 0
		for _, l := range SnapshotNow().Lines {
			if l.Text == "again" {
				n++
			}
		}
		return n >= 2
	})
}

func TestCommandChangeRestartsWhenActive(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	SetPolicy(commandPolicy(`/bin/sh -c 'echo first; sleep 60'`))
	Activate()
	waitFor(t, "first output", func() bool { return len(SnapshotNow().Lines) == 1 })
	SetPolicy(commandPolicy(`/bin/sh -c 'echo second; sleep 60'`))
	waitFor(t, "second output", func() bool {
		got := texts(SnapshotNow())
		return len(got) == 1 && got[0] == "second"
	})
}

func TestLineBufferIsTrimmed(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	SetPolicy(Policy{Command: `/bin/sh -c 'for i in 1 2 3 4 5; do echo $i; done'`, MaxLines: 3})
	Activate()
	waitFor(t, "exit", func() bool { return !SnapshotNow().Running && len(SnapshotNow().Lines) == 3 })
	got := texts(SnapshotNow())
	if got[len(got)-1] != "[exit 0]" || got[0] != "4" {
		t.Errorf("tail = %q", got)
	}
}
