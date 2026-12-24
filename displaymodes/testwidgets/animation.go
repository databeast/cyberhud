package testwidgets

import (
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// animation is per-instance frame state for the gallery: the hosting Region's
// hints and clock, the previous frame's instant, and a frame count.
//
// State is per instance, not package-level, so two regions showing the mode
// do not advance each other's animation. Time comes from the Region's clock,
// so the mode follows the region's speed and runs deterministically under a
// manual snapshot clock.
//
// Call Step exactly once per BuildView.
type animation struct {
	modeapi.PanelHints
	modeapi.RegionClock
	last   time.Time
	frames uint64
}

// newAnimation returns the frame state for an instance constructed with env:
// the region's hints and clock, and no frames yet.
func newAnimation(env modeapi.Env) animation {
	return animation{PanelHints: modeapi.NewPanelHints(env), RegionClock: modeapi.NewRegionClock(env)}
}

// Step begins a frame. It returns the animation time elapsed since the previous
// Step, capped, and increments the frame count. The first Step returns zero.
//
// maxStep is the largest real-time gap tolerated before treating it as a stall
// (zero means no cap). The cap is scaled by the clock's speed: it exists to
// hide a delayed frame, and at speed 3 an on-time frame legitimately carries
// three times the animation time. Capping unscaled would cap the speed itself.
func (a *animation) Step(maxStep time.Duration) time.Duration {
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
func (a *animation) Frames() uint64 {
	return a.frames
}
