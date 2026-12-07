package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 128x128 panels (square).

var MonoSlow128x128Style = def{
	name: "mono-slow-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128},
}

func buildMonoSlow128x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow128x128Style = def{
	name: "grayscale-slow-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128},
}

func buildGrayscaleSlow128x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast128x128Style = def{
	name: "grayscale-fast-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128},
}

func buildGrayscaleFast128x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var ColorSlow128x128Style = def{
	name: "color-slow-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128},
}

func buildColorSlow128x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}

var ColorFast128x128Style = def{
	name: "color-fast-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128},
}

func buildColorFast128x128(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, pol, ctx, d.p)
}
