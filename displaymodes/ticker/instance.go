package ticker

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	display.RegisterFactory("ticker", newInstance)
}

// instance implements modeapi.ModeInstance for the ticker mode. The
// embedded RegionClock is the hosting Region's animation clock, taken from the
// Env at construction.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env), RegionClock: modeapi.NewRegionClock(env)}
}

func (i *instance) ID() string  { return "ticker" }
func (i *instance) Activate()   {} // ticker has no background work
func (i *instance) Deactivate() {} // ticker has no background work

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return BuildView(hints, i.Clock().Now())
	}
	return style.PlainText("error")
}
