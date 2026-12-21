package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Template style declarations for 128x32 panels.

// MonoFast128x32Style targets a 1-bit panel with fast refresh (OLED), 128x32.
var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoFast128x32, MaxTier: tiercatalog.TierNormal},
}

// buildMonoFast128x32 builds mono-fast-128x32 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoFast128x32(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
