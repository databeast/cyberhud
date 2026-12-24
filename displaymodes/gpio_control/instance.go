package gpio_control

import (
	displaymodes "github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

func init() {
	displaymodes.RegisterFactory("gpio-control", newInstance)
}

// instance implements modeapi.ModeInstance for the GPIO Control mode. The
// cursor is a pin number, so it stays on its pin while rows change.
type instance struct {
	hints     textlayout.TextHints
	mgr       source.Snapshotter
	cursorPin int
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{
		hints: env.Hints,
		mgr:   source.GPIOControlManager(), // self-sourced from package singleton
	}
}

func (i *instance) ID() string { return "gpio-control" }

func (i *instance) Activate() {
	if i.mgr != nil {
		source.SetGPIOControlManager(i.mgr)
	}
}

// Deactivate holds nothing to release: the GPIO manager is the daemon's,
// shared with the gpio mode, and must stay wired for the next instance.
func (i *instance) Deactivate() {}

func (i *instance) BuildView() style.ViewData {
	pins := i.pins()
	rows := source.Rows(pins)
	if idx := source.CursorIndex(rows, i.cursorPin); idx >= 0 {
		i.cursorPin = rows[idx].Pin
	}
	return BuildView(pins, i.hints, i.cursorPin)
}

// pins returns the current GPIO pin snapshot, or nil if the manager is unavailable.
func (i *instance) pins() []gpiomgr.PinState {
	if i.mgr == nil {
		return nil
	}
	return i.mgr.Snapshot()
}
