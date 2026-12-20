package frameclock

import (
	"fmt"
	"sync"
	"time"
)

// Speed is the rate a Clock runs at relative to its time source. 1 is real
// time, 0.5 is half speed, 0 is paused. Negative speeds are not valid: time
// running backwards would make every mode's elapsed-time arithmetic produce
// negative deltas.
type Speed float64

// Normal is real-time speed.
const Normal Speed = 1

// Valid reports whether s can be applied to a Clock.
func (s Speed) Valid() bool { return s >= 0 }

// Clock is the animation time source for one Region.
//
// # Why per region
//
// Each Region owns a Clock and hands it to the mode it hosts. That lets every
// region run its animation at its own speed, set by the hosted mode's speed
// policy, and lets snapshot tests drive a region's clock without touching
// process-wide state, so they can run in parallel.
//
// # One instant per frame
//
// Now does not read the time source. It returns the instant sampled by the
// most recent BeginFrame, which the region renderer calls once at the start of
// every render pass. Everything a mode computes during a frame (cache key,
// view, sprites) therefore agrees on a single instant.
//
// # Speed changes are continuous
//
// The clock's time is anchor + (source - sourceAnchor) * speed. SetSpeed
// re-anchors at the current scaled instant, so changing speed bends the rate
// without moving the clock forwards or backwards.
//
// # Not for data
//
// A Clock measures animation time. Data samplers (thermal, storage, serial,
// network) must keep polling at real cadence regardless of animation speed and
// do not use it.
type Clock struct {
	mu sync.Mutex

	// source is the underlying time. time.Now on hardware; a stepped virtual
	// time for a manual clock.
	source func() time.Time

	// manual is the virtual source position for a manual clock. Only Advance
	// moves it.
	manual    time.Time
	manualSet bool

	sourceAnchor time.Time
	clockAnchor  time.Time
	speed        Speed
	frame        time.Time

	// held stops the clock at clockAnchor until Release, independent of
	// speed (the render pipeline's pause).
	held bool
}

// New returns a Clock that follows real time at Normal speed.
func New() *Clock {
	return newClock(time.Now)
}

// NewManual returns a Clock whose source only moves when Advance is called,
// starting at start. Speed still applies, so a mode configured to run at half
// speed advances half of each step, exactly as it would on hardware.
func NewManual(start time.Time) *Clock {
	c := &Clock{manual: start, manualSet: true}
	c.source = func() time.Time { return c.manual }
	c.init()
	return c
}

func newClock(source func() time.Time) *Clock {
	c := &Clock{source: source}
	c.init()
	return c
}

func (c *Clock) init() {
	now := c.source()
	c.sourceAnchor = now
	c.clockAnchor = now
	c.frame = now
	c.speed = Normal
}

// sample computes the scaled instant for the current source time. Caller holds
// c.mu.
func (c *Clock) sample() time.Time {
	if c.held {
		if c.clockAnchor.Before(c.frame) {
			return c.frame
		}
		return c.clockAnchor
	}
	elapsed := c.source().Sub(c.sourceAnchor)
	t := c.clockAnchor.Add(time.Duration(float64(elapsed) * float64(c.speed)))
	// The source is monotonic, but guard anyway: a clock that moved backwards
	// would break every mode's elapsed-time gate.
	if t.Before(c.frame) {
		return c.frame
	}
	return t
}

// BeginFrame samples the time source and fixes the instant Now returns until
// the next BeginFrame. The region renderer calls it once per render pass.
func (c *Clock) BeginFrame() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.frame = c.sample()
}

// Now returns the current frame's instant.
//
// Modes must only use differences between instants. Once speed has been
// anything but Normal, the absolute value no longer matches the wall clock.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.frame
}

// Speed returns the clock's current speed.
func (c *Clock) Speed() Speed {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.speed
}

// SetSpeed changes the clock's rate from this instant on. Setting the current
// speed is a no-op, so a mode can apply its policy every frame.
func (c *Clock) SetSpeed(s Speed) error {
	if !s.Valid() {
		return fmt.Errorf("frameclock: invalid speed %v (must be >= 0)", float64(s))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if s == c.speed {
		return nil
	}
	c.clockAnchor = c.sample()
	c.sourceAnchor = c.source()
	c.speed = s
	return nil
}

// Hold stops the clock at its current instant until Release, whatever its
// speed. Holding a held clock is a no-op.
func (c *Clock) Hold() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.held {
		return
	}
	c.clockAnchor = c.sample()
	c.sourceAnchor = c.source()
	c.held = true
}

// Release restarts a held clock from the instant it was held at, so the time
// it spent held does not count: an animation resumes where it stopped.
// Releasing a running clock is a no-op.
func (c *Clock) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.held {
		return
	}
	c.sourceAnchor = c.source()
	c.held = false
}

// Held reports whether the clock is held.
func (c *Clock) Held() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.held
}

// Advance moves a manual clock's source forward by d and begins a new frame at
// the resulting instant. The clock's own time moves by d scaled by its speed.
//
// It panics on a real-time clock: advancing hardware time is a programming
// error, not something to ignore silently. Non-positive durations are ignored.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.manualSet {
		panic("frameclock: Advance called on a real-time Clock")
	}
	if d <= 0 {
		return
	}
	c.manual = c.manual.Add(d)
	c.frame = c.sample()
}
