package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Template style declarations for 128x32 panels.

// MonoFast128x32Style targets a 1-bit panel with fast refresh (OLED), 128x32.
var MonoFast128x32Style = def{
	name: "mono-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32, MaxTier: tiercatalog.TierNormal},
}

// buildMonoFast128x32 builds mono-fast-128x32 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoFast128x32(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
