package source

import (
	"errors"

	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"periph.io/x/conn/v3/gpio"
)

// Snapshotter reports the GPIO pins' state. The daemon's *gpiomgr.Manager
// implements it, and Outputter.
type Snapshotter interface {
	Snapshot() []gpiomgr.PinState
}

// Outputter drives a GPIO output.
type Outputter interface {
	SetOutput(pinNum int, level gpio.Level) error
}

// gpioControlMgr is the GPIO manager the gpio-control mode reads pins from
// and toggles them through. Set via SetGPIOControlManager before any mode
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

// Toggle flips an output pin's level through mgr.
func Toggle(mgr Snapshotter, pin gpiomgr.PinState) error {
	out, ok := mgr.(Outputter)
	if !ok || mgr == nil {
		return errors.New("GPIO manager cannot drive outputs")
	}
	next := gpio.High
	if pin.Level {
		next = gpio.Low
	}
	return out.SetOutput(pin.Number, next)
}
