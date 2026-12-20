package input

import (
	"sync"
	"testing"
	"time"

	"periph.io/x/conn/v3/gpio"
)

// fakePin is a gpio.PinIn whose level a test sets.
type fakePin struct {
	name string
	mu   sync.Mutex
	L    gpio.Level
	P    gpio.Pull
}

func (p *fakePin) String() string { return p.name }

func (p *fakePin) Halt() error { return nil }

func (p *fakePin) Name() string { return p.name }

func (p *fakePin) Number() int { return 0 }

func (p *fakePin) Function() string { return "In" }

func (p *fakePin) WaitForEdge(time.Duration) bool { return false }

func (p *fakePin) DefaultPull() gpio.Pull { return gpio.Float }

func (p *fakePin) Pull() gpio.Pull { return p.P }

func (p *fakePin) In(pull gpio.Pull, _ gpio.Edge) error {
	p.P = pull
	return nil
}

func (p *fakePin) Read() gpio.Level {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.L
}

// fakePins is a PinSource of test pins by name.
type fakePins map[string]*fakePin

func (f fakePins) PinIn(name string) (gpio.PinIn, bool) {
	p, ok := f[name]
	return p, ok
}

func setLevel(p *fakePin, l gpio.Level) {
	p.mu.Lock()
	p.L = l
	p.mu.Unlock()
}

func TestPollerReportsDebouncedEdgesAndMissingPins(t *testing.T) {
	low := &fakePin{name: "GPIO5", L: gpio.High}
	high := &fakePin{name: "GPIO6", L: gpio.Low}
	p, missing, err := NewPoller([]Input{
		{ID: OK, Pin: "GPIO5"},
		{ID: But1, Pin: "GPIO6", ActiveHigh: true},
		{ID: But2, Pin: "GPIO99"},
	}, fakePins{"GPIO5": low, "GPIO6": high}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || missing[0].ID != But2 {
		t.Fatalf("missing = %+v, want BUT2", missing)
	}
	if p.Len() != 2 {
		t.Fatalf("Len = %d, want 2", p.Len())
	}
	if low.P != gpio.PullUp || high.P != gpio.PullDown {
		t.Fatalf("pulls = %v, %v; want up for active-low, down for active-high", low.P, high.P)
	}

	p.sample() // idle: nothing changed
	if len(p.edges) != 0 {
		t.Fatalf("%d edges reported while idle", len(p.edges))
	}

	setLevel(low, gpio.Low)   // active-low pressed
	setLevel(high, gpio.High) // active-high pressed
	p.sample()
	p.sample() // still held: no second edge
	if len(p.edges) != 2 {
		t.Fatalf("%d edges after one press each, want 2", len(p.edges))
	}
	for _, want := range []ID{OK, But1} {
		e := <-p.edges
		if e.Input != want || !e.Down {
			t.Fatalf("edge %+v, want %s down", e, want)
		}
	}

	setLevel(low, gpio.High)
	p.sample()
	if e := <-p.edges; e.Input != OK || e.Down {
		t.Fatalf("edge %+v, want OK up", e)
	}
}
