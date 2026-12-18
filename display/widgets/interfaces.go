package widgets

import "time"

// Renderable is the primary widget contract. Any type satisfying Renderable
// can be used with the Compositor and placement helpers.
// RenderFrame executes the widget's render logic for the current frame and
// returns a positioned Sprite, or nil if the widget cannot render (e.g.,
// invalid bounds).
type Renderable interface {
	RenderFrame() *Sprite
}

// Informer is what a widget declares about itself for suppression rules.
// A widget that does not implement it is never suppressed.
type Informer interface {
	// SlowSafe reports whether the widget draws a settled frame that is
	// meaningful on a slow (e-paper) panel, with no animation.
	SlowSafe() bool
}

// Animated marks a widget as having time-dependent internal state.
// The controlling display code calls Tick once per frame with the elapsed
// duration since the previous frame, advancing the widget's animation state.
type Animated interface {
	Tick(elapsed time.Duration)
}
