package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 400x240 panels (landscape).

var MonoFast400x240Style = def{
	name: "mono-fast-400x240",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240},
}

func buildMonoFast400x240(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast400x240BarsStyle = def{
	name: "mono-fast-400x240-bars",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240Bars},
}

func buildMonoFast400x240Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast400x240FocusStyle = def{
	name: "mono-fast-400x240-focus",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 240, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast400x240Focus, UsesRates: true},
}

func buildMonoFast400x240Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
