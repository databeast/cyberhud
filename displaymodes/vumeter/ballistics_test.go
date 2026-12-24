package vumeter

import (
	"testing"
	"time"
)

func TestScaleIsDecibels(t *testing.T) {
	cases := []struct {
		amp  float32
		want float64
	}{
		{0, 0},
		{1, 1},
		{2, 1},      // above full scale clamps
		{0.001, 0},  // -60 dB is below the floor
		{0.5, 0.875}, // -6 dB: (−6+48)/48
	}
	for _, c := range cases {
		if got := scale(c.amp); got < c.want-0.005 || got > c.want+0.005 {
			t.Errorf("scale(%v) = %v, want %v", c.amp, got, c.want)
		}
	}
}

func TestResolveWithoutClockIsTheReading(t *testing.T) {
	var b ballistics
	got := b.resolve(time.Time{}, []float32{1, 0.5}, true)
	if len(got) != 2 || got[0].Level != 1 || got[0].Peak != 1 {
		t.Fatalf("resolve = %+v", got)
	}
	if got[1].Level != got[1].Peak {
		t.Fatalf("no clock must not hold a peak: %+v", got[1])
	}
}

func TestResolveSlowPanelIsTheReading(t *testing.T) {
	var b ballistics
	now := time.Unix(100, 0)
	b.resolve(now, []float32{1}, false)
	got := b.resolve(now.Add(40*time.Millisecond), []float32{0}, false)
	if got[0].Level != 0 || got[0].Peak != 0 {
		t.Fatalf("slow panel smoothed or held: %+v", got[0])
	}
}

func TestResolveNoReadingIsQuietStereo(t *testing.T) {
	var b ballistics
	got := b.resolve(time.Unix(100, 0), nil, true)
	if len(got) != 2 || got[0].Level != 0 || got[1].Level != 0 {
		t.Fatalf("resolve(nil) = %+v, want two quiet channels", got)
	}
}

func TestMeterRisesFastAndFallsSlowly(t *testing.T) {
	var b ballistics
	now := time.Unix(100, 0)
	b.resolve(now, []float32{0}, true) // quiet start

	now = now.Add(100 * time.Millisecond)
	up := b.resolve(now, []float32{1}, true)[0].Level
	if up < 0.95 {
		t.Fatalf("after 100 ms of full scale the meter reads %v, want it nearly there", up)
	}

	now = now.Add(100 * time.Millisecond)
	down := b.resolve(now, []float32{0}, true)[0].Level
	if down < 0.6 || down >= up {
		t.Fatalf("100 ms after silence the meter reads %v, want a slow fall from %v", down, up)
	}
}

func TestPeakHoldsThenFalls(t *testing.T) {
	var b ballistics
	now := time.Unix(100, 0)
	b.resolve(now, []float32{0}, true)
	now = now.Add(100 * time.Millisecond)
	peak := b.resolve(now, []float32{1}, true)[0].Peak

	// Silence from here on; step in 50 ms frames.
	step := func(d time.Duration) peakOnly {
		now = now.Add(d)
		return peakOnly{b.resolve(now, []float32{0}, true)[0].Peak}
	}
	if got := step(500 * time.Millisecond).peak; got != peak {
		t.Fatalf("peak at +0.5 s = %v, want it held at %v", got, peak)
	}
	if got := step(2 * time.Second).peak; got >= peak {
		t.Fatalf("peak at +2.5 s = %v, want it fallen below %v", got, peak)
	}
	for i := 0; i < 20; i++ {
		step(time.Second)
	}
	if got := step(time.Second).peak; got > 0.001 {
		t.Fatalf("peak long after silence = %v, want 0", got)
	}
}

// peakOnly is a one-field result so the step helper reads clearly.
type peakOnly struct{ peak float64 }
