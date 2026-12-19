package source

import gpiomgr "github.com/databeast/cyberhud/hardware/gpio"

var gpioMgr interface {
	Snapshot() []gpiomgr.PinState
}

// SetGPIOManager registers the GPIO manager for the gpio mode instance to self-source pin data.
func SetGPIOManager(mgr interface{ Snapshot() []gpiomgr.PinState }) {
	gpioMgr = mgr
}

// GPIOManager returns the currently registered GPIO manager.
func GPIOManager() interface{ Snapshot() []gpiomgr.PinState } {
	return gpioMgr
}
