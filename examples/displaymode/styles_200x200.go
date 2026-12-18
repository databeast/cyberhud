package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 200x200 panels.

// MonoSlow200x200Style targets a 1-bit e-paper panel with slow refresh, 200x200.
var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoSlow200x200},
}

// buildMonoSlow200x200 builds mono-slow-200x200 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow200x200(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
