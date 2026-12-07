package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 300x400 panels (portrait).

var GrayscaleSlow300x400Style = def{
	name: "grayscale-slow-300x400",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow300x400},
}

func buildGrayscaleSlow300x400(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var ColorSlow300x400Style = def{
	name: "color-slow-300x400",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow300x400},
}

func buildColorSlow300x400(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
