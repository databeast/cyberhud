package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 16x8 LED matrix panels.

var GrayscaleFast16x8Style = def{
	name: "grayscale-fast-16x8",
	reqs: style.SurfaceRequirements{MinWidth: 16, MinHeight: 8, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast16x8},
}

func buildGrayscaleFast16x8(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
