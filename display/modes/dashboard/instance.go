package dashboard

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

// instance implements displaymodes.ModeInstance for the dashboard mode. The
// embedded RegionClock is the hosting Region's animation clock (it drives the
// hero layout's heartbeat), injected by Region.SetMode before Activate.
type instance struct {
	displaymodes.RegionClock
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string                    { return "dashboard" }
func (i *instance) Activate()                     {} // dashboard has no background work
func (i *instance) Deactivate()                   {} // dashboard has no background work
func (i *instance) ActionHandler() action.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return BuildView(hints, i.Clock().Now())
	}
	return style.ViewData{Items: []string{"error"}}
}

func (i *instance) RenderCacheKey() uint32 {
	return RenderCacheKey()
}
