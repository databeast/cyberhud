package styles

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// CPU style declarations for 128x160 panels (portrait).

var MonoSlow128x160Style = def{
	name: "mono-slow-128x160",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160},
}

func buildMonoSlow128x160(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var MonoSlow128x160CoresBarsStyle = def{
	name: "mono-slow-128x160-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160CoresBars},
}

func buildMonoSlow128x160CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var MonoSlow128x160CombinedGaugeStyle = def{
	name: "mono-slow-128x160-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x160CombinedGauge},
}

func buildMonoSlow128x160CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow128x160Style = def{
	name: "grayscale-slow-128x160",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160},
}

func buildGrayscaleSlow128x160(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow128x160CoresBarsStyle = def{
	name: "grayscale-slow-128x160-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160CoresBars},
}

func buildGrayscaleSlow128x160CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleSlow128x160CombinedGaugeStyle = def{
	name: "grayscale-slow-128x160-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x160CombinedGauge},
}

func buildGrayscaleSlow128x160CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast128x160Style = def{
	name: "grayscale-fast-128x160",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160},
}

func buildGrayscaleFast128x160(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast128x160CoresBarsStyle = def{
	name: "grayscale-fast-128x160-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160CoresBars},
}

func buildGrayscaleFast128x160CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var GrayscaleFast128x160CombinedGaugeStyle = def{
	name: "grayscale-fast-128x160-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x160CombinedGauge},
}

func buildGrayscaleFast128x160CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var ColorSlow128x160Style = def{
	name: "color-slow-128x160",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160},
}

func buildColorSlow128x160(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorSlow128x160CoresBarsStyle = def{
	name: "color-slow-128x160-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160CoresBars},
}

func buildColorSlow128x160CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorSlow128x160CombinedGaugeStyle = def{
	name: "color-slow-128x160-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x160CombinedGauge},
}

func buildColorSlow128x160CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}

var ColorFast128x160Style = def{
	name: "color-fast-128x160",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160},
}

func buildColorFast128x160(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, pol, ctx, d.p)
}

var ColorFast128x160CoresBarsStyle = def{
	name: "color-fast-128x160-cores-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160CoresBars},
}

func buildColorFast128x160CoresBars(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return coresBarsBuild(snap, pol, ctx, d.p)
}

var ColorFast128x160CombinedGaugeStyle = def{
	name: "color-fast-128x160-combined-gauge",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 160, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x160CombinedGauge},
}

func buildColorFast128x160CombinedGauge(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return combinedGaugeBuild(snap, pol, ctx, d.p)
}
