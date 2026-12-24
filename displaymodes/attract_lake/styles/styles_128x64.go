package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 128x64 panels.

var MonoFast128x64Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 64},
	Params: params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds the mono-fast-128x64 style for a 1-bit panel with
// fast refresh (OLED): full animation. It runs the shared engine; add calls
// after it to change this panel alone.
func buildMonoFast128x64(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
