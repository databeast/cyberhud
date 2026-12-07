package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
	scolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
)

// Params tunes the shared strain-list engine for one panel. BuildFn is the
// style's own build function; it calls strainListBuild by default and may add
// to or replace it.
type Params struct {
	BuildFn func(source.Snapshot, source.Policy, style.StyleContext, def) style.ViewData
}

type def struct {
	name string
	reqs style.SurfaceRequirements
	p    Params
}

var _ style.Style[source.Snapshot, source.Policy] = def{}

func (d def) Name() string                            { return d.name }
func (d def) Requirements() style.SurfaceRequirements { return d.reqs }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.reqs, hints)
}

func (d def) Build(data source.Snapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, pol, ctx, d)
	}
	return strainListBuild(data, pol, ctx, d.p)
}

// trackBG is the empty-track color behind the machine load strip.
var trackBG = color.RGBA{R: 40, G: 40, B: 40, A: 255}

// shadeFloor is the brightness a fill starts at, as a fraction of its color;
// the fill brightens to the full color at its tip (same look as the cpu mode).
const shadeFloor = 0.55

// loadColor maps a severity [0,1] to the green→amber→red ramp on color
// panels, plain bright foreground elsewhere (order and the "why" column carry
// the meaning there).
func loadColor(severity float64, isColor bool) color.RGBA {
	if !isColor {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return scolor.LoadRamp(severity)
}

// loadShading is a fill gradient in one hue, from shadeFloor brightness to
// full at the tip. Nil on 1-bit panels, which cannot show it.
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
