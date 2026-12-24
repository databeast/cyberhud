package launch

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/launch/source"
)

func init() {
	display.RegisterFactory("launch", newInstance)
}

// instance implements modeapi.ModeInstance for the launch mode. The
// process itself is shared by every instance (see source.Activate).
type instance struct{ modeapi.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env)}
}

func (i *instance) ID() string  { return "launch" }
func (i *instance) Activate()   { source.Activate() }
func (i *instance) Deactivate() { source.Deactivate() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return BuildView(hints)
}
