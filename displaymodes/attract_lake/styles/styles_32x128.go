package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// Lake style declarations for 32x128 panels.

var MonoFast32x128Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 32, H: 128},
	Params: params{BuildFn: buildMonoFast32x128},
}

// buildMonoFast32x128 builds the mono-fast-32x128 style for a 1-bit panel with
// fast refresh (OLED): full animation. It runs the shared engine; add calls
// after it to change this panel alone.
func buildMonoFast32x128(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
