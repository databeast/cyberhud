package attract_shapes

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("attract_shapes", newInstance)
}

// instance implements displaymodes.ModeInstance for the attract_shapes mode.
// Its embedded State carries the scene and the region clock, injected by
// Region.SetMode before Activate.
type instance struct {
	State
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string { return "attract_shapes" }

func (i *instance) Activate() {} // shapes is frame-driven, no background work

func (i *instance) Deactivate() {} // shapes is frame-driven, no background work

func (i *instance) ActionHandler() action.Handler { return nil }
