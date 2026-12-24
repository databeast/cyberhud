package dashboard

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
)

// instance implements modeapi.ModeInstance for the dashboard mode. The
// embedded RegionClock is the hosting Region's animation clock (it drives the
// hero layout's heartbeat), taken from the Env at construction.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env), RegionClock: modeapi.NewRegionClock(env)}
}

func (i *instance) ID() string  { return "dashboard" }
func (i *instance) Activate()   {} // dashboard has no background work
func (i *instance) Deactivate() {} // dashboard has no background work

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return BuildView(hints, i.Clock().Now())
	}
	return style.PlainText("error")
}
