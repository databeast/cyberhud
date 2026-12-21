package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_matrix/scene"
	"github.com/databeast/cyberhud/display/modes/attract_matrix/source"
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

// stageBuild is the engine every style of the mode drives. It resolves the
// rain's faces from the panel's font catalog (the matrix-code face for the
// columns, the largest face that fits for the splash), draws the rain at the
// frame's moment with the policy's knobs, and runs the frame's effects over
// it (see kit.Stage).
func stageBuild(v view, ctx style.StyleContext, _ params) style.ViewData {
	adv, rowH, face := source.ResolveMatrixFont(ctx)
	f := scene.Fonts{Rain: face, GlyphAdvance: adv, RowHeight: rowH, Splash: source.ResolveSplashFont(ctx)}
	return kit.Stage(scene.With(v.Knobs, f), v.Frame, ctx, v.Effects)
}
