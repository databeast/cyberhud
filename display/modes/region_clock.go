package displaymodes

import (
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
)

// RegionClock is embeddable per-instance storage for the hosting region's
// animation clock, filled at construction from the mode's [modeapi.Env].
//
// # What problem this solves
//
// Animated modes gate advancement on elapsed time. Reading time.Now ties that
// to the wall clock, which makes snapshot tests nondeterministic and gives no
// way to slow, speed up or pause a region. Each region owns a frameclock.Clock
// and passes it to the modes it constructs.
//
// # How to adopt it in a mode
//
//	type instance struct {
//	    displaymodes.RegionClock
//	    start time.Time
//	}
//
//	func newInstance(env modeapi.Env) modeapi.ModeInstance {
//	    return &instance{RegionClock: displaymodes.NewRegionClock(env)}
//	}
//
//	func (i *instance) Activate() { i.start = i.Clock().Now() }
//
//	func (i *instance) BuildView() style.ViewData {
//	    i.ApplySpeed(frameclock.Speed(GetPolicy().Speed))
//	    elapsed := i.Clock().Now().Sub(i.start)
//	    ...
//	}
//
// A mode with a speed policy calls ApplySpeed every frame. That is how the
// policy configures the region clock: it is a no-op when unchanged, and it
// picks up edits from `display <mode> speed=...` and `display config <region>
// speed=...` on the next frame without any extra plumbing. The mode then uses
// unscaled elapsed time; it must not multiply by speed itself.
//
// # Outside a region
//
// An instance built with no clock (a test calling BuildView on a bare
// instance) gets a fresh real-time clock from Clock, positioned at the current
// instant, which behaves like reading the wall clock. A test that needs time
// to move deterministically sets a manual clock with SetRegionClock.
type RegionClock struct {
	clock *frameclock.Clock
}

// NewRegionClock holds env's clock.
func NewRegionClock(env modeapi.Env) RegionClock { return RegionClock{clock: env.Clock} }

// SetRegionClock replaces the held clock. Only for tests that build an
// instance outside a region; a region passes its clock at construction.
func (c *RegionClock) SetRegionClock(clock *frameclock.Clock) { c.clock = clock }

// Clock returns the hosting region's clock, or a fresh real-time clock when
// the instance has none.
//
// The fallback is fresh on every call so its Now is always the current
// instant; speed set on it is discarded, which is harmless because nothing
// outside a region is configured with a speed.
func (c *RegionClock) Clock() *frameclock.Clock {
	if c.clock != nil {
		return c.clock
	}
	return frameclock.New()
}

// ApplySpeed sets the region clock to the mode's configured speed. An invalid
// speed is ignored: speed policy is validated when it is set, so an invalid
// value here can only come from a policy that bypassed validation, and the
// clock keeping its last good speed is the safe outcome.
func (c *RegionClock) ApplySpeed(s frameclock.Speed) {
	_ = c.Clock().SetSpeed(s)
}
