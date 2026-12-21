package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 400x240 panels.

var MonoFast400x240OverviewStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "overview"},
	p:  Params{BuildFn: buildMonoFast400x240Overview},
}

// buildMonoFast400x240Overview builds the mono-fast-400x240-overview style with the overview layout.
func buildMonoFast400x240Overview(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(v, ctx, d)
}
