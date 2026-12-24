package keyboard

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/databeast/cyberhud/hardware/input"
)

type fakeDevice struct {
	path   string
	events chan Event
	done   chan struct{}
	once   sync.Once

	mu      sync.Mutex
	grabbed bool
}

func newFakeDevice(path string) *fakeDevice {
	return &fakeDevice{path: path, events: make(chan Event, 16), done: make(chan struct{})}
}

func (d *fakeDevice) Path() string { return d.path }
func (d *fakeDevice) Name() string { return "fake" }

func (d *fakeDevice) Read() (Event, error) {
	select {
	case ev := <-d.events:
		return ev, nil
	case <-d.done:
		return Event{}, errors.New("closed")
	}
}

func (d *fakeDevice) Grab(on bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.grabbed = on
	return nil
}

func (d *fakeDevice) isGrabbed() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.grabbed
}

func (d *fakeDevice) Close() error {
	d.once.Do(func() { close(d.done) })
	return nil
}

func (d *fakeDevice) key(c Code, v Value) { d.events <- Event{Code: c, Value: v, At: time.Now()} }

// startManager runs a manager over dev.
func startManager(t *testing.T, dev *fakeDevice, cfg Config) *Manager {
	t.Helper()
	var once sync.Once
	cfg.Find = func(func(string) bool) []Device {
		var out []Device
		once.Do(func() { out = []Device{dev} })
		return out
	}
	m, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	m.Start()
	t.Cleanup(m.Stop)
	waitFor(t, func() bool { return len(m.Status().Devices) == 1 })
	return m
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func expectEdge(t *testing.T, m *Manager, want input.Edge) {
	t.Helper()
	select {
	case got := <-m.Edges():
		if got.Input != want.Input || got.Down != want.Down {
			t.Fatalf("edge = %v/%v, want %v/%v", got.Input, got.Down, want.Input, want.Down)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("no edge, want %v", want.Input)
	}
}

func expectNoEdge(t *testing.T, m *Manager) {
	t.Helper()
	select {
	case got := <-m.Edges():
		t.Fatalf("unexpected edge %v", got.Input)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestNotGrabbedReadsOnlyTheChord(t *testing.T) {
	dev := newFakeDevice("/dev/input/event0")
	m := startManager(t, dev, Config{Keys: []Code{103}})

	if dev.isGrabbed() || m.Grabbed() {
		t.Fatal("manager starts grabbed")
	}
	dev.key(103, Press)
	dev.key(103, Release)
	expectNoEdge(t, m)

	// The chord toggles the grab on.
	dev.key(29, Press)
	dev.key(56, Press)
	dev.key(34, Press)
	waitFor(t, m.Grabbed)
	if !dev.isGrabbed() {
		t.Fatal("device not grabbed after the chord")
	}
	dev.key(34, Release)
	dev.key(56, Release)
	dev.key(29, Release)

	dev.key(103, Press)
	expectEdge(t, m, input.Edge{Input: "KEY_UP", Down: true})
	dev.key(103, Repeat)
	dev.key(103, Release)
	expectEdge(t, m, input.Edge{Input: "KEY_UP", Down: false})

	// A key that is not configured is not an input.
	dev.key(30, Press)
	dev.key(30, Release)
	expectNoEdge(t, m)

	// The chord releases the grab.
	dev.key(29, Press)
	dev.key(56, Press)
	dev.key(34, Press)
	waitFor(t, func() bool { return !m.Grabbed() })
	if dev.isGrabbed() {
		t.Fatal("device still grabbed after the chord")
	}
}

func TestGrabOnStartGrabsTheDevice(t *testing.T) {
	dev := newFakeDevice("/dev/input/event1")
	m := startManager(t, dev, Config{GrabOnStart: true, Keys: []Code{28}})
	waitFor(t, dev.isGrabbed)
	if !m.Grabbed() {
		t.Fatal("manager not grabbed")
	}
	dev.key(28, Press)
	expectEdge(t, m, input.Edge{Input: "KEY_ENTER", Down: true})
}

func TestSetGrabbedAndStopReleaseTheDevice(t *testing.T) {
	dev := newFakeDevice("/dev/input/event2")
	m := startManager(t, dev, Config{})
	m.SetGrabbed(true)
	if !dev.isGrabbed() {
		t.Fatal("SetGrabbed(true) did not grab")
	}
	if got := m.Toggle(); got || dev.isGrabbed() {
		t.Fatal("Toggle did not release")
	}
	m.SetGrabbed(true)
	m.Stop()
	if dev.isGrabbed() {
		t.Fatal("Stop left the device grabbed")
	}
	if _, open := <-m.Edges(); open {
		t.Fatal("edges not closed by Stop")
	}
}

func TestSinkReceivesEventsOnlyWhileGrabbed(t *testing.T) {
	dev := newFakeDevice("/dev/input/event3")
	var mu sync.Mutex
	var got []Code
	m := startManager(t, dev, Config{Sink: func(ev Event) {
		mu.Lock()
		got = append(got, ev.Code)
		mu.Unlock()
	}})
	dev.key(30, Press)
	waitFor(t, func() bool { return len(dev.events) == 0 })
	time.Sleep(20 * time.Millisecond) // the reader has taken the event; let it finish handling it
	m.SetGrabbed(true)
	dev.key(31, Press)
	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got) == 1
	})
	if got[0] != 31 {
		t.Fatalf("sink got %v, want only key 31", got)
	}
}

func TestParseCode(t *testing.T) {
	for in, want := range map[string]Code{"KEY_ENTER": 28, "key_up": 103, "g": 34, " KEY_G ": 34, "KEY_300": 300} {
		got, err := ParseCode(in)
		if err != nil || got != want {
			t.Errorf("ParseCode(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "KEY_NOPE", "KEY_0X1", "KEY_-3"} {
		if _, err := ParseCode(in); err == nil {
			t.Errorf("ParseCode(%q) succeeded", in)
		}
	}
	if got := Code(300).Name(); got != "KEY_300" {
		t.Errorf("Name of an unnamed code = %q", got)
	}
}
