package modeapi

import (
	"time"

	"github.com/databeast/cyberhud/display/action"
)

// Sequencer moves a region between modes over time, from outside any mode
// instance. A mode that rotates its own region (cycle) cannot do it from its
// instance, because the first switch deactivates that instance. It installs a
// Sequencer through Env.Sequence instead, which the region keeps across
// switches the sequencer itself makes (CauseMode).
//
// The region drops its sequencer on any other switch: a console command, an
// input action, a layout change. The sequencer therefore lasts exactly as long
// as nobody else has taken the region.
type Sequencer interface {
	// Tick is called once per frame of the region, on the render goroutine,
	// after the frame is drawn, with the region clock's instant. It requests
	// mode changes with CauseMode and must not block.
	Tick(now time.Time)
}

// ActionInterceptor is implemented by a Sequencer that takes some actions
// before the region's active mode sees them, so a bound input does the same
// thing whichever mode the sequencer has put on the region.
type ActionInterceptor interface {
	// Intercept handles the action id and reports true, or reports false for
	// an action that is not its own, which the active mode then handles.
	Intercept(id action.ID) bool
}
