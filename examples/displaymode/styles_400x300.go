package displaymode

import (
	"github.com/databeast/cyberhud/display/style"
)

// Template style declarations for 400x300 panels.

// MonoSlow400x300Style targets a 1-bit e-paper panel with slow refresh, 400x300.
var MonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds mono-slow-400x300 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow400x300(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}
