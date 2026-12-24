package source

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

func TestFormatSpan(t *testing.T) {
	for _, tc := range []struct {
		d    time.Duration
		want string
	}{
		{0, "<1m"},
		{59 * time.Second, "<1m"},
		{time.Minute, "1m"},
		{59 * time.Minute, "59m"},
		{time.Hour, "1h"},
		{47 * time.Hour, "47h"},
		{48 * time.Hour, "2d"},
		{400 * 24 * time.Hour, "400d"},
	} {
		if got := FormatSpan(tc.d); got != tc.want {
			t.Errorf("FormatSpan(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestRowFor(t *testing.T) {
	now := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	remote := host.Session{
		User: "pi", TTY: "pts/0", Remote: true, From: "10.0.0.2",
		Since: now.Add(-3 * time.Hour), LastInput: now.Add(-5 * time.Minute),
	}
	got := RowFor(remote, now)
	want := Row{User: "pi", From: "10.0.0.2", Idle: "5m", Age: "3h"}
	if got != want {
		t.Errorf("remote row = %+v, want %+v", got, want)
	}

	local := host.Session{User: "root", TTY: "tty1"}
	got = RowFor(local, now)
	want = Row{User: "root", From: "tty1", Idle: Unknown, Age: Unknown, Local: true}
	if got != want {
		t.Errorf("local row = %+v, want %+v", got, want)
	}
}

func TestPolicyPageFloorsOnSlowPanels(t *testing.T) {
	p := DefaultPolicy()
	if got := p.PageFor(true); got != DefaultPage {
		t.Errorf("fast page = %v, want %v", got, DefaultPage)
	}
	if got := p.PageFor(false); got != SlowPageFloor {
		t.Errorf("slow page = %v, want %v", got, SlowPageFloor)
	}
}

// waitFor polls cond until it holds or a second passes.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestReaderRefreshesOnWatchNotification(t *testing.T) {
	var users atomic.Value
	users.Store([]host.Session{{ID: "1", User: "pi"}})
	list := func() ([]host.Session, error) { return users.Load().([]host.Session), nil }
	var notify func()
	watch := func(n func()) (func(), error) { notify = n; return func() {}, nil }

	r := NewReader(list, watch)
	r.Start()
	defer r.Stop()
	if got, ok := r.Latest(); !ok || len(got.Sessions) != 1 {
		t.Fatalf("Latest after Start = %+v, %v; want one session", got, ok)
	}

	users.Store([]host.Session{{ID: "1", User: "pi"}, {ID: "2", User: "root"}})
	notify()
	waitFor(t, "the notified refresh", func() bool {
		got, _ := r.Latest()
		return len(got.Sessions) == 2
	})
}

func TestReaderKeepsLastGoodSessionsOnError(t *testing.T) {
	var fail atomic.Bool
	list := func() ([]host.Session, error) {
		if fail.Load() {
			return nil, errors.New("bus gone")
		}
		return []host.Session{{ID: "1", User: "pi"}}, nil
	}
	r := NewReader(list, nil)
	r.Read()
	fail.Store(true)
	r.Read()
	got, _ := r.Latest()
	if got.Err == nil || len(got.Sessions) != 1 {
		t.Fatalf("Latest after a failed read = %+v, want the last good sessions and the error", got)
	}
}

func TestReaderWithoutWatchStillStarts(t *testing.T) {
	r := NewReader(func() ([]host.Session, error) { return nil, nil }, func(func()) (func(), error) {
		return nil, host.ErrNoSessions
	})
	r.Start()
	r.Stop()
	r.Stop() // idempotent
	if _, ok := r.Latest(); !ok {
		t.Fatal("a reader whose watch failed should still have read once")
	}
}
