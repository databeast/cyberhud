package styles

import (
	"github.com/databeast/cyberhud/display/modes/system/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Params holds a style's knobs: its own build function.
type Params struct {
	BuildFn func(source.SystemSnapshot, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a system style: its identity, the text it
// needs the panel to hold, and its build function. The snapshot is the view:
// system's styles read no policy.
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.SystemSnapshot] = def{}

func (d def) ID() style.ID { return d.id }

func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data source.SystemSnapshot, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, ctx, d)
	}
	return adaptiveBuild(data, ctx, d)
}

// isColorPanel reports whether the panel can render color. Grayscale and mono
// fall back to plain bright text.
func isColorPanel(ctx style.StyleContext) bool {
	return ctx.Cap() >= style.ColorSlow
}

// adaptiveBuild is the fallback layout for skeleton styles (nil BuildFn),
// selected by fitness when the user has not picked a specific variant. It
// chooses a sensible content variant based on panel dimensions:
//   - Tiny panels (width < 64 or height < 64): the compact one-line name tag.
//   - Everything else: the default identity card.
func adaptiveBuild(data source.SystemSnapshot, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()
	if hints.PixelWidth < 64 || hints.PixelHeight < 64 {
		return buildCompactStyle(data, ctx, d)
	}
	return buildDefaultStyle(data, ctx, d)
}
