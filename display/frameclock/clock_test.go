package frameclock

import (
	"testing"
	"time"
)

var t0 = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

func TestManualClockAdvancesBySteps(t *testing.T) {
	c := NewManual(t0)
	c.Advance(33 * time.Millisecond)
	c.Advance(33 * time.Millisecond)
	if got := c.Now().Sub(t0); got != 66*time.Millisecond {
		t.Fatalf("elapsed %v, want 66ms", got)
	}
}

func TestSpeedScalesAdvance(t *testing.T) {
	c := NewManual(t0)
	if err := c.SetSpeed(0.5); err != nil {
		t.Fatal(err)
	}
	c.Advance(100 * time.Millisecond)
	if got := c.Now().Sub(t0); got != 50*time.Millisecond {
		t.Fatalf("elapsed %v at half speed, want 50ms", got)
	}
}

// TestSpeedChangeIsContinuous checks that changing speed bends the rate
// without moving the clock.
func TestSpeedChangeIsContinuous(t *testing.T) {
	c := NewManual(t0)
	c.Advance(100 * time.Millisecond)
	before := c.Now()

	if err := c.SetSpeed(3); err != nil {
		t.Fatal(err)
	}
	c.BeginFrame()
	if !c.Now().Equal(before) {
		t.Fatalf("speed change moved the clock: %v -> %v", before, c.Now())
	}

	c.Advance(10 * time.Millisecond)
	if got := c.Now().Sub(before); got != 30*time.Millisecond {
		t.Fatalf("elapsed %v after speed 3, want 30ms", got)
	}
}

func TestZeroSpeedPauses(t *testing.T) {
	c := NewManual(t0)
	if err := c.SetSpeed(0); err != nil {
		t.Fatal(err)
	}
	c.Advance(time.Second)
	if !c.Now().Equal(t0) {
		t.Fatalf("paused clock moved to %v", c.Now())
	}
	if err := c.SetSpeed(Normal); err != nil {
		t.Fatal(err)
	}
	c.Advance(time.Second)
	if got := c.Now().Sub(t0); got != time.Second {
		t.Fatalf("resumed clock elapsed %v, want 1s", got)
	}
}

func TestNegativeSpeedRejected(t *testing.T) {
	c := NewManual(t0)
	if err := c.SetSpeed(-1); err == nil {
		t.Fatal("negative speed accepted")
	}
	if c.Speed() != Normal {
		t.Fatalf("speed changed to %v after rejected set", c.Speed())
	}
}

// TestNowIsFixedWithinFrame checks Now returns the frame instant, not a fresh
// read of the source.
func TestNowIsFixedWithinFrame(t *testing.T) {
	src := t0
	c := newClock(func() time.Time { return src })
	c.BeginFrame()
	first := c.Now()
	src = src.Add(time.Second)
	if !c.Now().Equal(first) {
		t.Fatal("Now changed within a frame")
	}
	c.BeginFrame()
	if got := c.Now().Sub(first); got != time.Second {
		t.Fatalf("next frame elapsed %v, want 1s", got)
	}
}

func TestAdvancePanicsOnRealClock(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Advance on a real-time clock did not panic")
		}
	}()
	New().Advance(time.Millisecond)
}
