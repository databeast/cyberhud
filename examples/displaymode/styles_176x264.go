package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 176x264 panels.

// MonoSlow176x264Style targets a 1-bit e-paper panel with slow refresh, 176x264.
var MonoSlow176x264Style = def{
	name: "mono-slow-176x264",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow176x264},
}

// buildMonoSlow176x264 builds mono-slow-176x264 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow176x264(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
