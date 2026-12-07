package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 122x250 panels.

// MonoSlow122x250Style targets a 1-bit e-paper panel with slow refresh, 122x250.
var MonoSlow122x250Style = def{
	name: "mono-slow-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds mono-slow-122x250 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow122x250(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
