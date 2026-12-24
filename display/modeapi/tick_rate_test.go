package modeapi

import (
	"testing"
	"time"
)

type fixedRate time.Duration

func (f fixedRate) PreferredTickInterval() time.Duration { return time.Duration(f) }

func TestClampTickIntervalBoundaries(t *testing.T) {
	cases := []struct{ in, want time.Duration }{
		{-time.Second, MinTickInterval},
		{0, MinTickInterval},
		{MinTickInterval - 1, MinTickInterval},
		{MinTickInterval, MinTickInterval},
		{MinTickInterval + 1, MinTickInterval + 1},
		{250 * time.Millisecond, 250 * time.Millisecond},
		{MaxTickInterval - 1, MaxTickInterval - 1},
		{MaxTickInterval, MaxTickInterval},
		{MaxTickInterval + 1, MaxTickInterval},
		{time.Hour, MaxTickInterval},
	}
	for _, c := range cases {
		if got := ClampTickInterval(c.in); got != c.want {
			t.Errorf("ClampTickInterval(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestRegisterTickRateIgnoresEmptyIDAndNilProvider(t *testing.T) {
	RegisterTickRate("", fixedRate(50*time.Millisecond))
	RegisterTickRate("tick-test-nil-provider", nil)
	if got := TickInterval("", true); got != DefaultTickInterval {
		t.Errorf("empty mode ID was registered: TickInterval = %v", got)
	}
	// A registered nil provider would panic here.
	if got := TickInterval("tick-test-nil-provider", true); got != DefaultTickInterval {
		t.Errorf("nil provider was registered: TickInterval = %v", got)
	}
}

// A tick floor shortens the interval of the mode it asks for, and never
// lengthens one. It is told whether the panel is fast.
func TestTickFloorShortensOnlyTheModeItAsksFor(t *testing.T) {
	RegisterTickRate("tick-test-floor-fast", fixedRate(10*time.Millisecond))
	RegisterTickFloor(func(mode string, fast bool) time.Duration {
		switch mode {
		case "tick-test-floor-slow", "tick-test-floor-fast":
			if fast {
				return 33 * time.Millisecond
			}
		}
		return 0
	})
	RegisterTickFloor(nil)
	for mode, want := range map[string]time.Duration{
		"tick-test-floor-slow":  33 * time.Millisecond, // no provider: the default, shortened
		"tick-test-floor-fast":  10 * time.Millisecond, // already faster than the floor
		"tick-test-floor-other": DefaultTickInterval,
	} {
		if got := TickInterval(mode, true); got != want {
			t.Errorf("TickInterval(%q, fast) = %v, want %v", mode, got, want)
		}
	}
	if got := TickInterval("tick-test-floor-slow", false); got != DefaultTickInterval {
		t.Errorf("TickInterval on a slow panel = %v, want the floor to ask for nothing", got)
	}
}

// A provider's answer is clamped, so zero and negative answers land on the
// minimum rather than on the default.
func TestTickInterval(t *testing.T) {
	RegisterTickRate("tick-test-fast", fixedRate(50*time.Millisecond))
	RegisterTickRate("tick-test-tiny", fixedRate(time.Nanosecond))
	RegisterTickRate("tick-test-huge", fixedRate(time.Hour))
	RegisterTickRate("tick-test-negative", fixedRate(-time.Second))

	for mode, want := range map[string]time.Duration{
		"tick-test-fast":     50 * time.Millisecond,
		"tick-test-tiny":     MinTickInterval,
		"tick-test-huge":     MaxTickInterval,
		"tick-test-negative": MinTickInterval,
		"tick-test-unknown":  DefaultTickInterval,
		"":                   DefaultTickInterval,
	} {
		if got := TickInterval(mode, true); got != want {
			t.Errorf("TickInterval(%q) = %v, want %v", mode, got, want)
		}
	}
}
