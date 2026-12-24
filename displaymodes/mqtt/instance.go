package mqtt

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/mqtt/content"
)

func init() {
	display.RegisterFactory("mqtt", newInstance)
}

// instance implements modeapi.ModeInstance for the MQTT mode.
// It manages the broker connection lifecycle via Activate/Deactivate.
type instance struct{ modeapi.PanelHints }

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env)}
}

func (i *instance) ID() string { return "mqtt" }

// Activate connects to the broker using the current policy.
func (i *instance) Activate() {
	content.Activate()
}

// Deactivate disconnects from the broker. The message buffer is preserved.
func (i *instance) Deactivate() {
	content.Deactivate()
}

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return BuildView(hints)
}
