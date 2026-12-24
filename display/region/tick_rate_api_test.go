package region_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
)

func TestDefaultTickRateResolver_NonTickerModes(t *testing.T) {
	resolver := &region.DefaultTickRateResolver{}

	t.Run("dashboard mode returns 1000ms default", func(t *testing.T) {
		got := resolver.TickInterval("dashboard", true)
		want := 1000 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval(dashboard) = %v, want %v", got, want)
		}
	})

	t.Run("unknown mode returns 1000ms default", func(t *testing.T) {
		got := resolver.TickInterval("nonexistent-mode", true)
		want := 1000 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval(nonexistent-mode) = %v, want %v", got, want)
		}
	})

	t.Run("empty mode string returns 1000ms default", func(t *testing.T) {
		got := resolver.TickInterval("", true)
		want := 1000 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval('') = %v, want %v", got, want)
		}
	})
}

func TestClampInterval(t *testing.T) {
	resolver := &region.DefaultTickRateResolver{}

	t.Run("value within range is unchanged", func(t *testing.T) {
		// Register a provider that returns 500ms
		modeapi.RegisterTickRate("__test_clamp_500ms", &fixedProvider{500 * time.Millisecond})
		got := resolver.TickInterval("__test_clamp_500ms", true)
		want := 500 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval with 500ms provider = %v, want %v", got, want)
		}
	})

	t.Run("value below min is clamped to 1ms", func(t *testing.T) {
		// Register a provider that returns 0
		modeapi.RegisterTickRate("__test_clamp_0", &fixedProvider{0})
		got := resolver.TickInterval("__test_clamp_0", true)
		want := 1 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval with 0 provider = %v, want %v", got, want)
		}
	})

	t.Run("value above max is clamped to 10000ms", func(t *testing.T) {
		// Register a provider that returns 20000ms
		modeapi.RegisterTickRate("__test_clamp_20s", &fixedProvider{20000 * time.Millisecond})
		got := resolver.TickInterval("__test_clamp_20s", true)
		want := 10000 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval with 20000ms provider = %v, want %v", got, want)
		}
	})

	t.Run("exact min boundary returns min", func(t *testing.T) {
		modeapi.RegisterTickRate("__test_clamp_1ms", &fixedProvider{1 * time.Millisecond})
		got := resolver.TickInterval("__test_clamp_1ms", true)
		want := 1 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval with 1ms provider = %v, want %v", got, want)
		}
	})

	t.Run("exact max boundary returns max", func(t *testing.T) {
		modeapi.RegisterTickRate("__test_clamp_10s", &fixedProvider{10000 * time.Millisecond})
		got := resolver.TickInterval("__test_clamp_10s", true)
		want := 10000 * time.Millisecond
		if got != want {
			t.Errorf("TickInterval with 10000ms provider = %v, want %v", got, want)
		}
	})
}

// fixedProvider is a test helper that always returns a fixed interval.
type fixedProvider struct {
	interval time.Duration
}

func (f *fixedProvider) PreferredTickInterval() time.Duration {
	return f.interval
}
