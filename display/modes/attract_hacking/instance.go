package attract_hacking

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("attract_hacking", newInstance)
}

// instance embeds State, which carries the animation phase and the region
// clock injected by Region.SetMode before Activate.
type instance struct {
	State
}

var _ displaymodes.ModeInstance = (*instance)(nil)

func newInstance() displaymodes.ModeInstance { return &instance{} }

func (i *instance) ID() string { return "attract_hacking" }

func (i *instance) Activate() {}

func (i *instance) Deactivate() {}

func (i *instance) ActionHandler() action.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return i.State.BuildView(hints)
	}
	return style.ViewData{Items: []string{"error"}}
}
