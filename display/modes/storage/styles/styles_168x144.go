package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 168x144 panels (landscape).

var MonoFast168x144Style = def{
	name: "mono-fast-168x144",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144},
}

func buildMonoFast168x144(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast168x144BarsStyle = def{
	name: "mono-fast-168x144-bars",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144Bars},
}

func buildMonoFast168x144Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast168x144FocusStyle = def{
	name: "mono-fast-168x144-focus",
	reqs: style.SurfaceRequirements{MinWidth: 168, MinHeight: 144, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast168x144Focus, UsesRates: true},
}

func buildMonoFast168x144Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
