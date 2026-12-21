package cycle

import (
	"errors"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
)

// fakeControl is a runtime.ModeControl over one region's mode list.
type fakeControl struct {
	index int
	modes []modeapi.ModeID
	cur   int
}

func (c *fakeControl) Modes(region int) ([]modeapi.ModeID, bool) {
	return c.modes, region == c.index
}

func (c *fakeControl) Current(region int) modeapi.ModeID {
	if region != c.index {
		return ""
	}
	return c.modes[c.cur]
}

func (c *fakeControl) Next(region int) (modeapi.ModeID, error) {
	if region != c.index {
		return "", errors.New("no such region")
	}
	c.cur = (c.cur + 1) % len(c.modes)
	return c.modes[c.cur], nil
}

// TestCycleAdvancesOnRegionClock checks the sequencer is driven by the region
// clock: nothing happens before the interval elapses on that clock, and the
// target region advances exactly once when it does.
func TestCycleAdvancesOnRegionClock(t *testing.T) {
	prevPolicy := GetPolicy()
	prevControl := getControl()
	t.Cleanup(func() {
		SetPolicy(prevPolicy)
		WireControl(prevControl)
	})

	state := &fakeControl{index: 1, modes: []modeapi.ModeID{"clock", "dashboard", "ticker"}}
	WireControl(state)
	SetPolicy(Policy{Interval: 10 * time.Second, Regions: []int{1}})

	clock := frameclock.NewManual(time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC))
	inst := newInstance(modeapi.Env{Clock: clock}).(*cycleInstance)
	inst.Activate()

	clock.Advance(9 * time.Second)
	inst.BuildView()
	if got := state.Current(1); got != "clock" {
		t.Fatalf("advanced to %q before the interval elapsed", got)
	}

	clock.Advance(time.Second)
	inst.BuildView()
	if got := state.Current(1); got != "dashboard" {
		t.Fatalf("mode = %q after the interval, want dashboard", got)
	}

	// The interval restarts from the advance, so the next frame does nothing.
	clock.Advance(time.Second)
	inst.BuildView()
	if got := state.Current(1); got != "dashboard" {
		t.Fatalf("advanced again to %q one second after an advance", got)
	}
}
