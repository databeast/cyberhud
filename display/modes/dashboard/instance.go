package dashboard

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
)

// instance implements modeapi.ModeInstance for the dashboard mode. The
// embedded RegionClock is the hosting Region's animation clock (it drives the
// hero layout's heartbeat), injected by Region.SetMode before Activate.
type instance struct {
	displaymodes.PanelHints
	displaymodes.RegionClock
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env), RegionClock: displaymodes.NewRegionClock(env)}
}

func (i *instance) ID() string                     { return "dashboard" }
func (i *instance) Activate()                      {} // dashboard has no background work
func (i *instance) Deactivate()                    {} // dashboard has no background work
func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return BuildView(hints, i.Clock().Now())
	}
	return style.PlainText("error")
}
