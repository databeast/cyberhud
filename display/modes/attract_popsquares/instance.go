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

// instance implements displaymodes.ModeInstance for the popsquares mode.
type instance struct{}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string { return "attract_popsquares" }

func (i *instance) Activate() {} // popsquares has no background work (animation is frame-driven)

func (i *instance) Deactivate() {} // popsquares has no background work

func (i *instance) ActionHandler() action.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return BuildView(hints)
	}
	return style.ViewData{Items: []string{"error"}}
}

func (i *instance) RenderCacheKey() uint32 {
	return RenderCacheKey()
}
