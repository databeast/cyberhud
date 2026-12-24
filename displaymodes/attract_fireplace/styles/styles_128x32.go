package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 128x32 panels.

var MonoFast128x32Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 32},
	Params: params{BuildFn: buildMonoFast128x32},
}

// buildMonoFast128x32 builds the mono-fast-128x32 style: a 1-bit panel with fast refresh.
func buildMonoFast128x32(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
