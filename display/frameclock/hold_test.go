package frameclock

import (
	"testing"
	"time"
)

func TestHoldStopsTimeAndReleaseResumesWithoutAJump(t *testing.T) {
	start := time.Unix(1000, 0)
	c := NewManual(start)
	c.Advance(time.Second)
	held := c.Now()

	c.Hold()
	if !c.Held() {
		t.Fatal("Held() = false after Hold")
	}
	c.Advance(10 * time.Second)
	if got := c.Now(); !got.Equal(held) {
		t.Fatalf("held clock moved to %v, want %v", got, held)
	}

	c.Release()
	c.Advance(time.Second)
	if got, want := c.Now(), held.Add(time.Second); !got.Equal(want) {
		t.Fatalf("after release = %v, want %v (the held time must not count)", got, want)
	}
}

func TestHoldIsIndependentOfSpeed(t *testing.T) {
	c := NewManual(time.Unix(1000, 0))
	if err := c.SetSpeed(2); err != nil {
		t.Fatal(err)
	}
	c.Hold()
	held := c.Now()
	c.Advance(time.Second)
	if err := c.SetSpeed(4); err != nil {
		t.Fatal(err)
	}
	c.Advance(time.Second)
	if !c.Now().Equal(held) {
		t.Fatal("a speed change moved a held clock")
	}
	c.Release()
	c.Advance(time.Second)
	if got, want := c.Now(), held.Add(4*time.Second); !got.Equal(want) {
		t.Fatalf("after release at speed 4 = %v, want %v", got, want)
	}
	if c.Speed() != 4 {
		t.Fatalf("Speed() = %v, want 4", c.Speed())
	}
}

func TestHoldAndReleaseAreIdempotent(t *testing.T) {
	c := NewManual(time.Unix(1000, 0))
	c.Release() // running: no-op
	c.Hold()
	c.Hold()
	held := c.Now()
	c.Advance(time.Second)
	c.Release()
	c.Release()
	c.Advance(time.Second)
	if got, want := c.Now(), held.Add(time.Second); !got.Equal(want) {
		t.Fatalf("Now = %v, want %v", got, want)
	}
}
