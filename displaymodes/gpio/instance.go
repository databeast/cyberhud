package gpio

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/gpio/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

func init() {
	display.RegisterFactory("gpio", newInstance)
}

// instance implements modeapi.ModeInstance for the GPIO mode. The region
// clock drives list paging, so a snapshot pages the same way on every run.
type instance struct {
	modeapi.RegionClock
	hints    textlayout.TextHints
	mgr      interface{ Snapshot() []gpiomgr.PinState }
	warnings []string
	pager    source.Pager
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{
		RegionClock: modeapi.NewRegionClock(env),
		hints:       env.Hints,
		mgr:         source.GPIOManager(), // self-sourced from package singleton
		warnings:    env.Warnings,
	}
}

func (i *instance) ID() string { return "gpio" }

// Activate starts paging from the first page.
func (i *instance) Activate() {
	if i.mgr != nil {
		source.SetGPIOManager(i.mgr)
	}
	i.pager = source.Pager{}
}

// Deactivate holds nothing to release: the GPIO manager is the daemon's and
// must stay wired for the next instance.
func (i *instance) Deactivate() {}

func (i *instance) BuildView() style.ViewData {
	pins := i.pins()
	var panel []gpiomgr.PinState
	if pm, ok := i.mgr.(interface{ PanelSnapshot() []gpiomgr.PinState }); ok {
		panel = pm.PanelSnapshot()
	}
	return BuildView(pins, panel, i.hints, i.warnings, &i.pager, i.Clock().Now())
}

// pins returns the current GPIO pin snapshot, or nil if the manager is unavailable.
func (i *instance) pins() []gpiomgr.PinState {
	if i.mgr == nil {
		return nil
	}
	return i.mgr.Snapshot()
}

// SetPanelPins wires in the display panel's pins, for the panel view: the
// daemon passes the panel's pin assignments.
func SetPanelPins(pins []source.PanelPin) {
	source.PanelPins = append([]source.PanelPin(nil), pins...)
}

// SetScannedDevices wires in the I2C devices a bus scan knows, for the bus
// view: the daemon passes the STEMMA scanner's, which belongs to another mode.
func SetScannedDevices(f func() []source.ScannedDevice) {
	source.ScannedDevices = f
}

// SetGPIOManager registers the GPIO manager used by gpio instances.
func SetGPIOManager(mgr interface{ Snapshot() []gpiomgr.PinState }) {
	source.SetGPIOManager(mgr)
}
