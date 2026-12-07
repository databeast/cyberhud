package clock

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/clock/styles"
	"github.com/databeast/cyberhud/display/region"
)

// activeCadence is the render interval the configured style asks for, or zero
// when it is content with one render per second. Styles that animate between
// whole seconds (the odometer's rolling wheels) declare it in their Params.
//
// Only an explicitly configured style can ask: a style chosen by panel fitness
// is a plain clock.
func activeCadence() time.Duration {
	if c, ok := clockRegistry.Lookup(GetPolicy().Style).(styles.Cadenced); ok {
		return c.RenderCadence()
	}
	return 0
}

// tickRate is the clock's render cadence, followed live: the render loop
// re-reads it each pass, so changing the style retunes the region.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration {
	if c := activeCadence(); c > 0 {
		return c
	}
	return time.Second
}

func init() {
	region.RegisterTickRate("clock", tickRate{})
}
