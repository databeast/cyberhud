package clock

import (
	"time"

	"github.com/databeast/cyberhud/displaymodes/clock/styles"
	"github.com/databeast/cyberhud/display/modeapi"
)

// activeCadence is the render interval the chosen sub-style asks for, or zero
// when it is content with one render per second. Styles that animate between
// whole seconds (the odometer's rolling wheels) declare it in their Params.
// The tick rate is the mode's, not a region's, so a sub-style whose styles
// differ (nixie animates on fast color panels and holds still on slow and mono
// ones) asks for the first cadence any of its styles declares; a style that
// does not animate renders the same frame again and the render cache drops it.
//
// Only a chosen sub-style can ask: the automatic choice is a plain clock.
func activeCadence() time.Duration {
	sub := GetPolicy().Substyle
	if sub == "" {
		return 0
	}
	for _, s := range clockRegistry.Enumerate() {
		if s.ID().Substyle() != sub {
			continue
		}
		if c, ok := s.(styles.Cadenced); ok && c.RenderCadence() > 0 {
			return c.RenderCadence()
		}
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
	modeapi.RegisterTickRate("clock", tickRate{})
}
