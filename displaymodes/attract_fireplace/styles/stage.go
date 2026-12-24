package styles

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/attract_fireplace/scene"
	"github.com/databeast/cyberhud/displaymodes/attract_fireplace/source"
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

// stageBuild is the engine every style of the mode drives. It draws the fire
// at the frame's moment at the panel's size, with the policy's knobs and heat
// cells of cell pixels, and runs the frame's effects over it (see kit.Stage).
func stageBuild(v view, ctx style.StyleContext, cell int) style.ViewData {
	return kit.Stage(scene.With(v.Knobs, cell), v.Frame, ctx, v.Effects)
}
