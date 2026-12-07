package displaymodes

import (
	"sync"

	"github.com/databeast/cyberhud/display/frameclock"
)

// RegionClock is embeddable per-instance storage for the hosting Region's
// animation clock.
//
// # What problem this solves
//
// Animated modes gate advancement on elapsed time. Reading time.Now ties that
// to the wall clock, which makes snapshot tests nondeterministic and gives no
// way to slow, speed up or pause a region. Each Region owns a frameclock.Clock
// and injects it during SetMode via region.ClockReceiver, before Activate and
// before any BuildView. Embedding RegionClock gives a mode that clock.
//
// # How to adopt it in a mode
//
//	type instance struct {
//	    displaymodes.RegionClock
//	    start time.Time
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
// # Outside a Region
//
// An instance constructed outside a Region (a test calling BuildView on a
// bare instance) has no injected clock. Clock then returns a fresh real-time
// clock positioned at the current instant, which behaves like reading the
// wall clock. A test that needs time to move deterministically injects a
// manual clock with SetRegionClock instead.
type RegionClock struct {
	mu    sync.RWMutex
	clock *frameclock.Clock
}

// SetRegionClock records the hosting Region's clock. Called by Region.SetMode;
// modes do not call it themselves.
func (c *RegionClock) SetRegionClock(clock *frameclock.Clock) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clock = clock
}

// Clock returns the hosting Region's clock, or a fresh real-time clock when
// the instance was not activated by a Region.
//
// The fallback is fresh on every call so its Now is always the current
// instant; speed set on it is discarded, which is harmless because nothing
// outside a Region is configured with a speed.
func (c *RegionClock) Clock() *frameclock.Clock {
	c.mu.RLock()
	clock := c.clock
	c.mu.RUnlock()
	if clock != nil {
		return clock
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
