package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 64x128 panels.

var MonoFast64x128Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 64, H: 128},
	Params: params{BuildFn: buildMonoFast64x128},
}

// buildMonoFast64x128 builds the mono-fast-64x128 style: a 1-bit panel with fast refresh.
func buildMonoFast64x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
