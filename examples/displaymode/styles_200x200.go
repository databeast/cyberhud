package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 200x200 panels.

// MonoSlow200x200Style targets a 1-bit e-paper panel with slow refresh, 200x200.
var MonoSlow200x200Style = def{
	name: "mono-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow200x200},
}

// buildMonoSlow200x200 builds mono-slow-200x200 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow200x200(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
