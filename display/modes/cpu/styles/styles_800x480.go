package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 800x480 panels (landscape).

var MonoSlow800x480Style = def{
	name: "mono-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480},
}

func buildMonoSlow800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var MonoSlow800x480CoresBarsStyle = def{
	name: "mono-slow-800x480-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480CoresBars},
}

func buildMonoSlow800x480CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var MonoSlow800x480CombinedGaugeStyle = def{
	name: "mono-slow-800x480-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480CombinedGauge},
}

func buildMonoSlow800x480CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow800x480Style = def{
	name: "grayscale-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480},
}

func buildGrayscaleSlow800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow800x480CoresBarsStyle = def{
	name: "grayscale-slow-800x480-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480CoresBars},
}

func buildGrayscaleSlow800x480CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow800x480CombinedGaugeStyle = def{
	name: "grayscale-slow-800x480-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480CombinedGauge},
}

func buildGrayscaleSlow800x480CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast800x480Style = def{
	name: "grayscale-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480},
}

func buildGrayscaleFast800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast800x480CoresBarsStyle = def{
	name: "grayscale-fast-800x480-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480CoresBars},
}

func buildGrayscaleFast800x480CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast800x480CombinedGaugeStyle = def{
	name: "grayscale-fast-800x480-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480CombinedGauge},
}

func buildGrayscaleFast800x480CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var ColorSlow800x480Style = def{
	name: "color-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480},
}

func buildColorSlow800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorSlow800x480CoresBarsStyle = def{
	name: "color-slow-800x480-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480CoresBars},
}

func buildColorSlow800x480CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorSlow800x480CombinedGaugeStyle = def{
	name: "color-slow-800x480-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480CombinedGauge},
}

func buildColorSlow800x480CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var ColorFast800x480Style = def{
	name: "color-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480},
}

func buildColorFast800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorFast800x480CoresBarsStyle = def{
	name: "color-fast-800x480-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480CoresBars},
}

func buildColorFast800x480CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorFast800x480CombinedGaugeStyle = def{
	name: "color-fast-800x480-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480CombinedGauge},
}

func buildColorFast800x480CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
