package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 400x240 panels.

var MonoFast400x240OverviewStyle = def{
	name: "mono-fast-400x240-overview",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240Overview},
}

// buildMonoFast400x240Overview builds the mono-fast-400x240-overview style with the overview layout.
func buildMonoFast400x240Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}
