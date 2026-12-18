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
	RegisterTickRate("", fixedRate(time.Second))
	RegisterTickRate("tick-test-nil-provider", nil)
	if HasTickRate("") {
		t.Error("empty mode ID was registered")
	}
	if HasTickRate("tick-test-nil-provider") {
		t.Error("nil provider was registered")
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
		if got := TickInterval(mode); got != want {
			t.Errorf("TickInterval(%q) = %v, want %v", mode, got, want)
		}
	}
}
