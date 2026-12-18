package gauges

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("gauges", newInstance)
}

// instance implements modeapi.ModeInstance for the gauges mode.
type instance struct {
	displaymodes.PanelHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string { return "gauges" }

func (i *instance) Activate() {}

func (i *instance) Deactivate() {}

func (i *instance) ActionHandler() modeapi.Handler { return nil }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return BuildView(hints)
	}
	return style.PlainText("error")
}
