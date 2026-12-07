package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 128x32 panels (tiny).

var MonoSlow128x32Style = def{
	name: "mono-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x32},
}

func buildMonoSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var MonoSlow128x32CoresBarsStyle = def{
	name: "mono-slow-128x32-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x32CoresBars},
}

func buildMonoSlow128x32CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var MonoSlow128x32CombinedGaugeStyle = def{
	name: "mono-slow-128x32-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x32CombinedGauge},
}

func buildMonoSlow128x32CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var MonoFast128x32Style = def{
	name: "mono-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32},
}

func buildMonoFast128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var MonoFast128x32CoresBarsStyle = def{
	name: "mono-fast-128x32-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32CoresBars},
}

func buildMonoFast128x32CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var MonoFast128x32CombinedGaugeStyle = def{
	name: "mono-fast-128x32-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32CombinedGauge},
}

func buildMonoFast128x32CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow128x32Style = def{
	name: "grayscale-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x32},
}

func buildGrayscaleSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow128x32CoresBarsStyle = def{
	name: "grayscale-slow-128x32-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x32CoresBars},
}

func buildGrayscaleSlow128x32CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow128x32CombinedGaugeStyle = def{
	name: "grayscale-slow-128x32-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x32CombinedGauge},
}

func buildGrayscaleSlow128x32CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var ColorSlow128x32Style = def{
	name: "color-slow-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x32},
}

func buildColorSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorSlow128x32CoresBarsStyle = def{
	name: "color-slow-128x32-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x32CoresBars},
}

func buildColorSlow128x32CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorSlow128x32CombinedGaugeStyle = def{
	name: "color-slow-128x32-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x32CombinedGauge},
}

func buildColorSlow128x32CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
