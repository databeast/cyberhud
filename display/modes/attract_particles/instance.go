package attract_particles

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("attract_particles", newInstance)
}

// instance implements displaymodes.ModeInstance for the particles mode. Its
// embedded State carries the swarm and the region clock, injected by
// Region.SetMode before Activate.
type instance struct {
	State
}

// Compile-time interface compliance check.
var _ displaymodes.ModeInstance = (*instance)(nil)

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string { return "attract_particles" }

func (i *instance) Activate() {} // particles mode is frame-driven, no background work

func (i *instance) Deactivate() {} // particles mode is frame-driven, no background work

func (i *instance) ActionHandler() action.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return i.State.BuildView(hints)
	}
	return style.ViewData{Items: []string{"error"}}
}
