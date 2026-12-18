package gpio_control

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

func init() {
	displaymodes.RegisterFactory("gpio-control", newInstance)
}

// instance implements modeapi.ModeInstance for the GPIO Control mode.
type instance struct {
	hints  textlayout.TextHints
	mgr    interface{ Snapshot() []gpiomgr.PinState }
	cursor int
	topRow int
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
// shared with the gpio mode, and must stay wired for the next instance
// (clearing it here left a re-activated gpio-control with no pins). Only the
// cached snapshot, which drives Toggle, is dropped.
func (i *instance) Deactivate() {
	source.SetSnapshot(nil)
}

func (i *instance) ActionHandler() modeapi.Handler { return instanceHandler{i} }

func (i *instance) BuildView() style.ViewData {
	pins := i.pins()
	// Update the shared snapshot so the action handler can read it for Toggle.
	source.SetSnapshot(pins)
	vd := BuildView(pins, i.hints, i.cursor)
	// Apply scroll state clamping.
	ctx := style.NewStyleContext(i.hints, style.NoDecor())
	maxVisible := ctx.Layout(0).MaxVisibleRows(ctx.Metrics(tiercatalog.TierNormal))
	i.cursor, i.topRow = modekit.ClampList(i.cursor, i.topRow, maxVisible, len(vd.Text.Rows))
	vd.Cursor = style.CursorAt(i.cursor)
	vd.TopRow = i.topRow

	return vd
}

// pins returns the current GPIO pin snapshot, or nil if the manager is unavailable.
func (i *instance) pins() []gpiomgr.PinState {
	if i.mgr == nil {
		return nil
	}
	return i.mgr.Snapshot()
}
