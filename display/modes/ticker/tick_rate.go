package ticker

import (
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

func init() {
	modeapi.RegisterTickRate("ticker", &tickerTickProvider{})
}

// tickerTickProvider implements modeapi.TickRateProvider for the ticker mode.
// It reads the current ticker policy's AutoScroll interval to derive the
// preferred tick interval.
type tickerTickProvider struct{}

// PreferredTickInterval returns the ticker mode's preferred tick interval:
// the policy's AutoScroll, or 1s (the default tick interval) without one.
func (t *tickerTickProvider) PreferredTickInterval() time.Duration {
	if d := PolicySnapshot().AutoScroll; d > 0 {
		return d
	}
	return time.Second
}
