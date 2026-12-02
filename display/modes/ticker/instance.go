package ticker

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("ticker", newInstance)
}

// instance implements displaymodes.ModeInstance for the ticker mode. The
// embedded RegionClock is the hosting Region's animation clock, injected by
// Region.SetMode before Activate.
type instance struct {
	displaymodes.RegionClock
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string                    { return "ticker" }
func (i *instance) Activate()                     {} // ticker has no background work
func (i *instance) Deactivate()                   {} // ticker has no background work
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
