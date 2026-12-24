package source

import (
	"errors"

	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// Snapshotter reports the GPIO pins' state. The daemon's *gpiomgr.Manager
// implements it, and Configurer.
type Snapshotter interface {
	Snapshot() []gpiomgr.PinState
}

// Configurer sets a pin's function, refusing one something else controls.
type Configurer interface {
	Configure(pin int, f gpiomgr.Function) error
}

// gpioControlMgr is the GPIO manager the gpio-control mode reads pins from
// and sets them through. Set via SetGPIOControlManager before any mode
// activation; with none, the mode shows no pins.
var gpioControlMgr Snapshotter

// SetGPIOControlManager registers the GPIO manager for the gpio-control mode.
// Call from the daemon wiring (cmd/cyberhudd) before any mode activation.
func SetGPIOControlManager(mgr Snapshotter) {
	gpioControlMgr = mgr
}

// GPIOControlManager returns the configured GPIO manager.
func GPIOControlManager() Snapshotter {
	return gpioControlMgr
}

// Set sets pin to f through mgr.
func Set(mgr Snapshotter, pin int, f gpiomgr.Function) error {
	c, ok := mgr.(Configurer)
	if !ok || mgr == nil {
		return errors.New("GPIO manager cannot configure pins")
	}
	return c.Configure(pin, f)
}
