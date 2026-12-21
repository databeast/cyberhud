package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
	scolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
)

// Params tunes the shared sub-style engines for one panel. BuildFn is the
// style's own build function; it calls its sub-style's engine (or
// defaultBuild, for the plain per-panel style) and may add to or replace it.
type Params struct {
	BuildFn func(source.Snapshot, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a cpu style. The snapshot is the view: cpu's
// styles read no policy.
type def struct {
	id   style.ID
	need style.TextNeed
	p    Params
}

var _ style.Style[source.Snapshot] = def{}

func (d def) ID() style.ID                            { return d.id }
func (d def) Requirements() style.SurfaceRequirements { return d.id.RequirementsWith(d.need) }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(data source.Snapshot, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, ctx, d)
	}
	return defaultBuild(data, ctx, d.p)
}

// defaultBuild is the layout of the plain per-panel style (no sub-style
// suffix), which fitness selects when the user has not chosen a sub-style.
// The default sub-style is cores-bars.
func defaultBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	return coresBarsBuild(snap, ctx, p)
}

// trackBG is the empty-track color behind a bar or gauge, so zero load still
// reads as "a meter at zero" rather than blank space.
var trackBG = color.RGBA{R: 40, G: 40, B: 40, A: 255}

// loadColor colors a core by its load: the green→amber→red ramp on color
// panels, plain bright foreground elsewhere (fill length carries the load).
func loadColor(load float64, isColor bool) color.RGBA {
	if !isColor {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return scolor.LoadRamp(load)
}

// shadeFloor is the brightness a fill starts at, as a fraction of its load
// color; the fill brightens to the full color at its tip.
const shadeFloor = 0.55

// loadShading returns the fill gradient shared by bars and the gauge: one hue
// (the load color) ramping from shadeFloor brightness where the fill starts to
// full brightness at its tip. Nil on 1-bit panels, which cannot show
// intermediate brightness.
func loadShading(col color.RGBA, ctx style.StyleContext) *progressbar.GradientFill {
	if ctx.Cap() < style.GrayscaleSlow {
		return nil
	}
	return &progressbar.GradientFill{Stops: []gradient.ColorStop{
		{Position: 0, Color: scolor.Scale(col, shadeFloor)},
		{Position: 1, Color: col},
	}}
}

// isColorPanel reports whether the panel can render color.
func isColorPanel(ctx style.StyleContext) bool {
	return ctx.Cap() >= style.ColorSlow
}
