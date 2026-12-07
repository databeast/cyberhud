package region

import (
	"testing"
	"time"
)

type fixedRate time.Duration

func (f fixedRate) PreferredTickInterval() time.Duration { return time.Duration(f) }

func TestClampIntervalBoundaries(t *testing.T) {
	cases := []struct{ in, want time.Duration }{
		{-time.Second, minTickInterval},
		{0, minTickInterval},
		{minTickInterval - 1, minTickInterval},
		{minTickInterval, minTickInterval},
		{minTickInterval + 1, minTickInterval + 1},
		{250 * time.Millisecond, 250 * time.Millisecond},
		{maxTickInterval - 1, maxTickInterval - 1},
		{maxTickInterval, maxTickInterval},
		{maxTickInterval + 1, maxTickInterval},
		{time.Hour, maxTickInterval},
	}
	for _, c := range cases {
		if got := clampInterval(c.in); got != c.want {
			t.Errorf("clampInterval(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestRegisterTickRateIgnoresEmptyIDAndNilProvider(t *testing.T) {
	RegisterTickRate("", fixedRate(time.Second))
	RegisterTickRate("tick-test-nil-provider", nil)
	if TestHasTickRateProvider("") {
		t.Error("empty mode ID was registered")
	}
	if TestHasTickRateProvider("tick-test-nil-provider") {
		t.Error("nil provider was registered")
	}
}

func TestDefaultTickRateResolver(t *testing.T) {
	RegisterTickRate("tick-test-fast", fixedRate(50*time.Millisecond))
	RegisterTickRate("tick-test-tiny", fixedRate(time.Nanosecond))
	RegisterTickRate("tick-test-huge", fixedRate(time.Hour))

	d := &DefaultTickRateResolver{}
	for mode, want := range map[string]time.Duration{
		"tick-test-fast":    50 * time.Millisecond,
		"tick-test-tiny":    minTickInterval,
		"tick-test-huge":    maxTickInterval,
		"tick-test-unknown": defaultTickInterval,
		"":                  defaultTickInterval,
	} {
		if got := d.TickInterval(mode); got != want {
			t.Errorf("TickInterval(%q) = %v, want %v", mode, got, want)
		}
	}
}

// TickRateProvider documents that the resolver clamps whatever a provider
// answers to [1ms, 10000ms]. Zero (covered in display/region/tests) and negative
// answers therefore land on the 1ms floor rather than on the default.
func TestDefaultTickRateResolverClampsNegativeAnswers(t *testing.T) {
	RegisterTickRate("tick-test-negative", fixedRate(-time.Second))
	if got := (&DefaultTickRateResolver{}).TickInterval("tick-test-negative"); got != minTickInterval {
		t.Errorf("TickInterval = %v, want %v", got, minTickInterval)
	}
}
