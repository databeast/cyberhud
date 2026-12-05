package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
)

// Thermal style declarations for 168x144 panels.

var MonoFast168x144OverviewStyle = def{
	name: "mono-fast-168x144-overview",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144Overview},
}

// buildMonoFast168x144Overview builds the mono-fast-168x144-overview style with the overview layout.
func buildMonoFast168x144Overview(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildOverviewStyle(snap, pol, ctx, d)
}

var MonoFast168x144CompactStyle = def{
	name: "mono-fast-168x144-compact",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144Compact},
}

// buildMonoFast168x144Compact builds the mono-fast-168x144-compact style with the compact layout.
func buildMonoFast168x144Compact(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildCompactStyle(snap, pol, ctx, d)
}
