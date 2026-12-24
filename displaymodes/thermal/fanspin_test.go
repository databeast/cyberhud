package thermal

import (
	"math"
	"testing"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

func TestSpinnerAdvances(t *testing.T) {
	fans := []host.Fan{
		{HasRPM: true, RPM: 4500},
		{HasRPM: true}, // stopped
	}
	var s spinner
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	first := s.advance(t0, fans)
	if len(first) != 2 || first[0] != 0 || first[1] != 0 {
		t.Fatalf("first frame = %v, want both fans at angle 0", first)
	}

	next := s.advance(t0.Add(100*time.Millisecond), fans)
	if next[0] <= 0 || next[0] >= 2*math.Pi {
		t.Errorf("turning fan angle = %v, want within (0, 2π)", next[0])
	}
	if next[1] != 0 {
		t.Errorf("stopped fan angle = %v, want 0", next[1])
	}

	// An instant that is not after the last moves nothing.
	if again := s.advance(t0.Add(100*time.Millisecond), fans); again[0] != next[0] {
		t.Errorf("same instant moved the fan: %v then %v", next[0], again[0])
	}
}

func TestSpinnerRestartsWhenFanCountChanges(t *testing.T) {
	var s spinner
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	one := []host.Fan{{HasRPM: true, RPM: 4500}}
	s.advance(t0, one)
	s.advance(t0.Add(time.Second), one)

	two := append(one, host.Fan{HasRPM: true, RPM: 4500})
	if got := s.advance(t0.Add(2*time.Second), two); len(got) != 2 || got[0] != 0 {
		t.Errorf("after the fan count changed = %v, want two fans at angle 0", got)
	}
}

func TestSpinnerReturnsACopy(t *testing.T) {
	var s spinner
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	fans := []host.Fan{{HasRPM: true, RPM: 4500}}
	s.advance(t0, fans)
	got := s.advance(t0.Add(100*time.Millisecond), fans)
	was := got[0]
	got[0] = 99
	if next := s.advance(t0.Add(100*time.Millisecond), fans); next[0] != was {
		t.Errorf("a caller changing the returned angles changed the spinner: %v, want %v", next[0], was)
	}
}

func TestWantsFanTick(t *testing.T) {
	for _, c := range []struct {
		substyle string
		want     bool
	}{
		{"fans", true},
		{"color-fast-240x240-fans", true},
		{"overview", false},
		{"", false},
		{"fansy", false},
	} {
		if got := wantsFanTick(c.substyle); got != c.want {
			t.Errorf("wantsFanTick(%q) = %v, want %v", c.substyle, got, c.want)
		}
	}
}
