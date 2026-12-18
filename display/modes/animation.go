package displaymodes

import (
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// Animation is embeddable per-instance frame state for an animated mode: the
// hosting Region's clock, the previous frame's instant, and a frame count.
//
// # What problem this solves
//
// Animated modes each kept a package-level lastTick and frameCounter. Package
// state is shared by every Region running the mode, so two regions showing the
// same mode advanced each other's animation, and tests had to reset it by hand
// between renders. Embedding Animation makes that state per instance, and it
// reads time from the Region's clock, so the mode follows the region's speed
// and runs deterministically under a manual snapshot clock.
//
// # Usage
//
//	type instance struct {
//	    displaymodes.Animation
//	}
//
//	func (i *instance) BuildView() style.ViewData {
//	    i.ApplySpeed(frameclock.Speed(GetPolicy().Speed))
//	    elapsed := i.Step(maxTickElapsed)
//	    ... advance the effect by elapsed; i.Frames() for frame-stepped effects
//	}
//
// Call Step exactly once per BuildView, after ApplySpeed.
type Animation struct {
	PanelHints
	RegionClock
	last   time.Time
	frames uint64
}

// NewAnimation returns the frame state for an instance constructed with env:
// the region's hints and clock, and no frames yet.
func NewAnimation(env modeapi.Env) Animation {
	return Animation{PanelHints: NewPanelHints(env), RegionClock: NewRegionClock(env)}
}

// Step begins a frame. It returns the animation time elapsed since the previous
// Step, capped, and increments the frame count. The first Step returns zero.
//
// maxStep is the largest real-time gap the mode tolerates before treating it as
// a stall (zero means no cap). The cap is scaled by the clock's speed: it exists
// to hide a delayed frame, and at speed 3 an on-time frame legitimately carries
// three times the animation time. Capping unscaled would cap the speed itself.
func (a *Animation) Step(maxStep time.Duration) time.Duration {
	clock := a.Clock()
	now := clock.Now()
	a.frames++

	var elapsed time.Duration
	if !a.last.IsZero() {
		elapsed = now.Sub(a.last)
		if elapsed < 0 {
			elapsed = 0
		}
		if maxStep > 0 {
			if limit := time.Duration(float64(maxStep) * float64(clock.Speed())); elapsed > limit {
				elapsed = limit
			}
		}
	}
	a.last = now
	return elapsed
}

// Frames returns how many frames have been stepped. It is 1 during the first
// frame's BuildView.
func (a *Animation) Frames() uint64 {
	return a.frames
}
