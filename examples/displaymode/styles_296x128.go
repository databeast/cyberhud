package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 296x128 panels.

// MonoSlow296x128Style targets a 1-bit e-paper panel with slow refresh, 296x128.
var MonoSlow296x128Style = def{
	name: "mono-slow-296x128",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds mono-slow-296x128 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow296x128(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
