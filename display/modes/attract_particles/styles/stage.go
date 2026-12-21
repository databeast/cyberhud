package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_particles/scene"
	"github.com/databeast/cyberhud/display/modes/attract_particles/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// The mode's kit types, at its own knobs.
type (
	def    = kit.DefOf[source.Policy]
	params = kit.ParamsOf[source.Policy]
	view   = kit.ViewOf[source.Policy]
)

// NewRegistry is the mode's style registry over defs, in order.
func NewRegistry(defs ...def) *kit.RegistryOf[source.Policy] {
	return kit.NewRegistryOf(defs...)
}

// stageBuild is the engine every style of the mode drives. It draws the
// fireflies at the frame's moment at the panel's size, with the policy's
// knobs, and runs the frame's effects over them (see kit.Stage).
func stageBuild(v view, ctx style.StyleContext, _ params) style.ViewData {
	return kit.Stage(scene.With(v.Knobs), v.Frame, ctx, v.Effects)
}
