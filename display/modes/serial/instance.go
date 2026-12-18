package serial

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/serial/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

func init() {
	displaymodes.RegisterFactory("serial", newInstance)
}

// instance implements modeapi.ModeInstance for the serial mode.
// It manages the serial monitor lifecycle via Activate/Deactivate.
type instance struct {
	hints textlayout.TextHints
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{hints: env.Hints}
}

func (i *instance) ID() string { return "serial" }

// Activate starts the serial monitor background goroutine.
func (i *instance) Activate() {
	source.Activate()
}

// Deactivate stops the serial monitor background goroutine.
func (i *instance) Deactivate() {
	source.Deactivate()
}

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	return BuildView(i.hints)
}
