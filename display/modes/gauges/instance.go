package gauges

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("gauges", newInstance)
}

// instance implements modeapi.ModeInstance for the gauges mode. The gauges
// are pushed from outside, so it has no sampler to start or stop.
type instance struct {
	displaymodes.PanelHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string { return "gauges" }

func (i *instance) Activate() {}

func (i *instance) Deactivate() {}

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return BuildView(hints)
}
