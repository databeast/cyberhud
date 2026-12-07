package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 13x9 LED matrix panels.

var ColorFast13x9Style = def{
	name: "color-fast-13x9",
	reqs: style.SurfaceRequirements{MinWidth: 13, MinHeight: 9, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast13x9},
}

func buildColorFast13x9(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
