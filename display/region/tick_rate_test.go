package region

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

type fixedRate time.Duration

func (f fixedRate) PreferredTickInterval() time.Duration { return time.Duration(f) }

// The default resolver answers from the modes' registered providers.
func TestDefaultTickRateResolver(t *testing.T) {
	modeapi.RegisterTickRate("tick-test-region-fast", fixedRate(50*time.Millisecond))

	d := &DefaultTickRateResolver{}
	for mode, want := range map[string]time.Duration{
		"tick-test-region-fast":    50 * time.Millisecond,
		"tick-test-region-unknown": modeapi.DefaultTickInterval,
	} {
		if got := d.TickInterval(mode, true); got != want {
			t.Errorf("TickInterval(%q) = %v, want %v", mode, got, want)
		}
	}
}
