package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 400x240 panels (landscape).

var MonoFast400x240Style = def{
	name: "mono-fast-400x240",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240},
}

func buildMonoFast400x240(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
