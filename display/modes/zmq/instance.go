package zmq

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	displaymodes.RegisterFactory("zmq", newInstance)
}

// instance implements modeapi.ModeInstance for the ZMQ mode.
// It manages the ZMQ subscription lifecycle via Activate/Deactivate.
type instance struct{ displaymodes.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string { return "zmq" }

// Activate starts the ZMQ receiver using the current policy.
func (i *instance) Activate() {
	content.Activate()
}

// Deactivate stops the ZMQ receiver. The message buffer is preserved.
func (i *instance) Deactivate() {
	content.Deactivate()
}

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return BuildView(hints)
}
