package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 480x800 panels.

// MonoSlow480x800Style targets a 1-bit e-paper panel with slow refresh, 480x800.
var MonoSlow480x800Style = def{
	name: "mono-slow-480x800",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow480x800},
}

// buildMonoSlow480x800 builds mono-slow-480x800 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow480x800(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
