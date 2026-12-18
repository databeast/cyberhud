package gpio

import (
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/gpio/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

func init() {
	displaymodes.RegisterFactory("gpio", newInstance)
}

// instance implements modeapi.ModeInstance for the GPIO mode.
type instance struct {
	hints    textlayout.TextHints
	mgr      interface{ Snapshot() []gpiomgr.PinState }
	warnings []string
	cursor   int
	topRow   int
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{
		hints:    env.Hints,
		mgr:      source.GPIOManager(), // self-sourced from package singleton
		warnings: env.Warnings,
	}
}

func (i *instance) ID() string { return "gpio" }

func (i *instance) Activate() {
	if i.mgr != nil {
		source.SetGPIOManager(i.mgr)
	}
}

// Deactivate holds nothing to release: the GPIO manager is the daemon's and
// must stay wired for the next instance (clearing it here left a re-activated
// gpio mode with no pins).
func (i *instance) Deactivate() {}

func (i *instance) ActionHandler() modeapi.Handler { return instanceHandler{i} }

func (i *instance) BuildView() style.ViewData {
	pins := i.pins()
	vd := BuildView(pins, i.hints, i.warnings)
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

// SetGPIOManager registers the GPIO manager used by gpio instances.
func SetGPIOManager(mgr interface{ Snapshot() []gpiomgr.PinState }) {
	source.SetGPIOManager(mgr)
}
