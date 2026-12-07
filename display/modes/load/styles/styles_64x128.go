package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 64x128 panels (portrait).

var MonoSlow64x128Style = def{
	name: "mono-slow-64x128",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow64x128},
}

func buildMonoSlow64x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var MonoFast64x128Style = def{
	name: "mono-fast-64x128",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast64x128},
}

func buildMonoFast64x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow64x128Style = def{
	name: "grayscale-slow-64x128",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow64x128},
}

func buildGrayscaleSlow64x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var ColorSlow64x128Style = def{
	name: "color-slow-64x128",
	reqs: style.SurfaceRequirements{MinWidth: 64, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow64x128},
}

func buildColorSlow64x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
