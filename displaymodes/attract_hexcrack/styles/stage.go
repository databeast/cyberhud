package styles

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/attract_hexcrack/scene"
	"github.com/databeast/cyberhud/displaymodes/attract_hexcrack/source"
)

// The mode's kit types, at its own knobs.
type (
	def    = kit.DefOf[source.Policy]
	params = kit.ParamsOf[source.Policy]
	view   = kit.ViewOf[source.Policy]
)

// stageBuild is the engine every style of the mode drives. It draws the
// scene with the policy's password at the frame's moment at the panel's size,
// and runs the frame's effects over it (see kit.Stage).
func stageBuild(v view, ctx style.StyleContext, _ params) style.ViewData {
	return kit.Stage(scene.With(v.Knobs), v.Frame, ctx, v.Effects)
}
