package cycle

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
)

func init() {
	display.RegisterFactory("cycle", newInstance)
}

// cycleInstance implements modeapi.ModeInstance and modeapi.Actor for the
// cycle mode. It draws a placeholder and installs the rotation as the region's
// sequencer when activated; the rotation does the cycling, and outlives this
// instance when it moves its own region off the placeholder.
type cycleInstance struct {
	rt       *rotation
	sequence func(modeapi.Sequencer)
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &cycleInstance{rt: newRotation(env), sequence: env.Sequence}
}

func (i *cycleInstance) ID() string { return ModeID }

// Activate installs the rotation as the region's sequencer.
func (i *cycleInstance) Activate() {
	if i.sequence != nil {
		i.sequence(i.rt)
	}
}

// Deactivate has nothing to stop: the rotation belongs to the region, which
// drops it when something other than the rotation switches the region.
func (i *cycleInstance) Deactivate() {}

// Invoke implements modeapi.Actor. While the placeholder is up the dispatcher
// has already offered the action to the rotation; this covers an instance
// invoked directly.
func (i *cycleInstance) Invoke(id action.ID) { i.rt.Intercept(id) }

// BuildView returns the fixed "Cycling modes..." row.
func (i *cycleInstance) BuildView() style.ViewData {
	return style.PlainText("Cycling modes...")
}
