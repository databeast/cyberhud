package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 32x128 panels.

var MonoFast32x128Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 32, H: 128},
	Params: params{BuildFn: buildMonoFast32x128},
}

// buildMonoFast32x128 builds the mono-fast-32x128 style: a 1-bit panel with fast refresh.
func buildMonoFast32x128(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
