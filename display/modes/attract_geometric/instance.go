package attract_geometric

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("attract_geometric", newInstance)
}

// instance implements displaymodes.ModeInstance for the geometric attract mode.
// Its embedded State carries the clusters and the region clock, injected by
// Region.SetMode before Activate.
type instance struct {
	State
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string { return "attract_geometric" }

func (i *instance) Activate() {} // animation is frame-driven, no background work

func (i *instance) Deactivate() {} // no background work to stop

func (i *instance) ActionHandler() action.Handler { return nil }
