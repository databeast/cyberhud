package tests

import (
	"testing"
	"time"

	tickermode "github.com/databeast/cyberhud/display/modes/ticker"
	"github.com/databeast/cyberhud/display/region"
)

// The ticker mode registers a TickRateProvider driven by its AutoScrollMS
// policy. This lives with the other mode-integration tests rather than in
// display/region so region's own test binary does not link a display mode.
func TestDefaultTickRateResolver_TickerMode(t *testing.T) {
	resolver := &region.DefaultTickRateResolver{}

	cases := []struct {
		name         string
		autoScrollMS int
		want         time.Duration
	}{
		{"AutoScrollMS=50 returns 50ms", 50, 50 * time.Millisecond},
		{"AutoScrollMS=200 returns 200ms", 200, 200 * time.Millisecond},
		{"AutoScrollMS=0 returns default 1000ms", 0, 1000 * time.Millisecond},
		{"negative AutoScrollMS is normalized to 0 by SetPolicy, returns default 1000ms", -100, 1000 * time.Millisecond},
		{"AutoScrollMS exceeding 10s is clamped to 10s", 15000, 10000 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tickermode.SetPolicy(tickermode.Policy{
				Font:         "auto",
				LineMode:     "truncate",
				Direction:    "vertical",
				AutoScroll:   time.Duration(tc.autoScrollMS) * time.Millisecond,
			})
			defer tickermode.SetPolicy(tickermode.DefaultPolicy())

			if got := resolver.TickInterval("ticker"); got != tc.want {
				t.Errorf("TickInterval(ticker) = %v, want %v", got, tc.want)
			}
		})
	}
}
