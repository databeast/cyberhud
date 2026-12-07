package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 400x300 panels.

// MonoSlow400x300Style targets a 1-bit e-paper panel with slow refresh, 400x300.
var MonoSlow400x300Style = def{
	name: "mono-slow-400x300",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds mono-slow-400x300 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow400x300(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
