package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 160x128 panels (landscape).

var MonoSlow160x128Style = def{
	name: "mono-slow-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow160x128},
}

func buildMonoSlow160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow160x128Style = def{
	name: "grayscale-slow-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow160x128},
}

func buildGrayscaleSlow160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast160x128Style = def{
	name: "grayscale-fast-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128},
}

func buildGrayscaleFast160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var ColorSlow160x128Style = def{
	name: "color-slow-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow160x128},
}

func buildColorSlow160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var ColorFast160x128Style = def{
	name: "color-fast-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128},
}

func buildColorFast160x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
