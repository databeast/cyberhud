package styles

import "github.com/databeast/cyberhud/display/style"

// Fireplace style declarations for 128x64 panels.

var MonoFast128x64Style = def{
	Panel:  style.ID{Cap: style.MonoFast, W: 128, H: 64},
	Params: params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds the mono-fast-128x64 style: a 1-bit panel with fast refresh.
func buildMonoFast128x64(v view, ctx style.StyleContext, _ def) style.ViewData {
	return stageBuild(v, ctx, 1)
}
