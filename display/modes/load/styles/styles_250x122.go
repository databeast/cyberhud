package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 250x122 panels (landscape).

var GrayscaleSlow250x122Style = def{
	name: "grayscale-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow250x122},
}

func buildGrayscaleSlow250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var ColorSlow250x122Style = def{
	name: "color-slow-250x122",
	reqs: style.SurfaceRequirements{MinWidth: 250, MinHeight: 122, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow250x122},
}

func buildColorSlow250x122(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
