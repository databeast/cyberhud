package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds the hand-tweakable knobs for a single storage style. BuildFn is
// the style's own build function; it calls its variant's layout (buildBarsStyle
// or buildFocusStyle) and may add to or replace it.
type Params struct {
	BuildFn func(snapshot source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData
	// UsesRates marks a style that shows transfer rates, so the mode redraws
	// it when only the rates change. Styles without it are not redrawn on the
	// once-a-second rate tick.
	UsesRates bool
}

// def is the declaration form of a storage style: name + surface requirements
// + layout tweaks. It implements style.Style[source.StorageSnapshot, source.Policy].
type def struct {
	name string
	reqs style.SurfaceRequirements
	p    Params
}

var _ style.Style[source.StorageSnapshot, source.Policy] = def{}

func (d def) Name() string                            { return d.name }
func (d def) Requirements() style.SurfaceRequirements { return d.reqs }

// UsesRates reports whether the style shows transfer rates (Params.UsesRates).
func (d def) UsesRates() bool { return d.p.UsesRates }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.reqs, hints)
}

func (d def) Build(snapshot source.StorageSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snapshot, pol, ctx, d)
	}
	return buildBarsStyle(snapshot, pol, ctx, d)
}
