package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 168x144 panels (landscape).

var MonoFast168x144Style = def{
	name: "mono-fast-168x144",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144},
}

func buildMonoFast168x144(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
