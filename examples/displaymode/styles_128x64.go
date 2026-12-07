package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 128x64 panels.

// MonoFast128x64Style targets a 1-bit panel with fast refresh (OLED), 128x64.
var MonoFast128x64Style = def{
	name: "mono-fast-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds mono-fast-128x64 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoFast128x64(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
