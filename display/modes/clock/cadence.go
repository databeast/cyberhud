package clock

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/clock/styles"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
)

// activeCadence is the render interval the chosen sub-style asks for, or zero
// when it is content with one render per second. Styles that animate between
// whole seconds (the odometer's rolling wheels) declare it in their Params;
// every style of a sub-style declares the same cadence.
//
// Only a chosen sub-style can ask: the automatic choice is a plain clock.
func activeCadence() time.Duration {
	sub := GetPolicy().Substyle
	if sub == "" {
		return 0
	}
	for _, s := range clockRegistry.Enumerate() {
		if style.SubstyleOf(s.Name()) != sub {
			continue
		}
		if c, ok := s.(styles.Cadenced); ok {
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
	region.RegisterTickRate("clock", tickRate{})
}
