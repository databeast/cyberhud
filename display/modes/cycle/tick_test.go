package cycle

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/coordinator"
	"github.com/databeast/cyberhud/display/frameclock"
)

// TestCycleAdvancesOnRegionClock checks the sequencer is driven by the region
// clock: nothing happens before the interval elapses on that clock, and the
// target region advances exactly once when it does.
func TestCycleAdvancesOnRegionClock(t *testing.T) {
	prevPolicy := GetPolicy()
	prevState := getGlobalModeState()
	t.Cleanup(func() {
		SetPolicy(prevPolicy)
		WireState(prevState)
	})

	state := coordinator.NewState(coordinator.Region{
		Index:   1,
		Modes:   []string{"clock", "dashboard", "ticker"},
		Default: "clock",
	})
	WireState(state)
	SetPolicy(Policy{Interval: 10 * time.Second, Regions: []int{1}})

	clock := frameclock.NewManual(time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC))
	inst := newInstance().(*cycleInstance)
	inst.SetRegionClock(clock)
	inst.Activate()

	clock.Advance(9 * time.Second)
	inst.BuildView()
	if got := state.CurrentMode(1); got != "clock" {
		t.Fatalf("advanced to %q before the interval elapsed", got)
	}

	clock.Advance(time.Second)
	inst.BuildView()
	if got := state.CurrentMode(1); got != "dashboard" {
		t.Fatalf("mode = %q after the interval, want dashboard", got)
	}

	// The interval restarts from the advance, so the next frame does nothing.
	clock.Advance(time.Second)
	inst.BuildView()
	if got := state.CurrentMode(1); got != "dashboard" {
		t.Fatalf("advanced again to %q one second after an advance", got)
	}
}
