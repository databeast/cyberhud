package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 212x104 panels.

// MonoSlow212x104Style targets a 1-bit e-paper panel with slow refresh, 212x104.
var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoSlow212x104},
}

// buildMonoSlow212x104 builds mono-slow-212x104 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow212x104(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
