package clock

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/host"
)

func init() {
	displaymodes.RegisterFactory("clock", newInstance)
}

// instance implements modeapi.ModeInstance for the clock mode.
//
// The embedded PanelHints holds this instance's own region hints, from the Env
// it was constructed with, so two regions running clock on different panels
// lay out independently.
type instance struct {
	displaymodes.PanelHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string { return "clock" }

func (i *instance) Activate() {} // clock has no background work

func (i *instance) Deactivate() {} // clock has no background work

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	// Hints come from this instance, not from a global. Falls back to the legacy
	// store only for instances built outside a Region (tooling and tests).
	if hints, ok := i.Hints(); ok {
		return BuildView(wallClock(), hints)
	}
	return style.PlainText("error")
}

// The time of day is data, so clock reads the host's wall clock rather than
// the region's animation clock: the face must show real time at any region
// speed and follow NTP corrections.

// wallClock is the time of day the face shows: the host's wall clock, which a
// snapshot test (same package) replaces to script the time.
var wallClock = host.Now
