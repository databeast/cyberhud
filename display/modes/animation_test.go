package displaymodes

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
)

func newTestAnimation() (*Animation, *frameclock.Clock) {
	clock := frameclock.NewManual(time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC))
	a := &Animation{}
	a.SetRegionClock(clock)
	return a, clock
}

func TestAnimationStepFirstFrameIsZero(t *testing.T) {
	a, _ := newTestAnimation()
	if got := a.Step(0); got != 0 {
		t.Fatalf("first Step = %v, want 0", got)
	}
	if a.Frames() != 1 {
		t.Fatalf("Frames = %d after one Step, want 1", a.Frames())
	}
}

func TestAnimationStepReturnsFrameGap(t *testing.T) {
	a, clock := newTestAnimation()
	a.Step(0)
	clock.Advance(33 * time.Millisecond)
	if got := a.Step(80 * time.Millisecond); got != 33*time.Millisecond {
		t.Fatalf("Step = %v, want 33ms", got)
	}
}

func TestAnimationStepCapsStalls(t *testing.T) {
	a, clock := newTestAnimation()
	a.Step(0)
	clock.Advance(time.Second)
	if got := a.Step(80 * time.Millisecond); got != 80*time.Millisecond {
		t.Fatalf("Step after a 1s stall = %v, want the 80ms cap", got)
	}
}

// TestAnimationStepCapScalesWithSpeed checks the stall cap does not cap the
// region speed: an on-time frame at speed 3 carries 3x its real duration.
func TestAnimationStepCapScalesWithSpeed(t *testing.T) {
	a, clock := newTestAnimation()
	if err := clock.SetSpeed(3); err != nil {
		t.Fatal(err)
	}
	a.Step(0)
	clock.Advance(33 * time.Millisecond)
	if got := a.Step(80 * time.Millisecond); got != 99*time.Millisecond {
		t.Fatalf("Step at speed 3 = %v, want 99ms", got)
	}
}
