package attract_popsquares

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

// Compile-time interface compliance check.
var _ displaymodes.ModeInstance = (*instance)(nil)

func init() {
	displaymodes.RegisterFactory("attract_popsquares", newInstance)
}

// instance implements displaymodes.ModeInstance for the popsquares mode. Its
// embedded State carries the animation phase and the region clock, injected
// by Region.SetMode before Activate.
type instance struct {
	State
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string { return "attract_popsquares" }

func (i *instance) Activate() {} // popsquares has no background work (animation is frame-driven)

func (i *instance) Deactivate() {} // popsquares has no background work

func (i *instance) ActionHandler() action.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return i.State.BuildView(hints)
	}
	return style.ViewData{Items: []string{"error"}}
}
