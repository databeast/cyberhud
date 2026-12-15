package launch

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("launch", newInstance)
}

// instance implements displaymodes.ModeInstance for the launch mode. The
// process itself is shared by every instance (see source.Activate).
type instance struct{}

func newInstance() displaymodes.ModeInstance { return &instance{} }

func (i *instance) ID() string                    { return "launch" }
func (i *instance) Activate()                     { source.Activate() }
func (i *instance) Deactivate()                   { source.Deactivate() }
func (i *instance) ActionHandler() action.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		return style.ViewData{Items: []string{"error"}}
	}
	return BuildView(hints)
}

func (i *instance) RenderCacheKey() uint32 { return RenderCacheKey() }
