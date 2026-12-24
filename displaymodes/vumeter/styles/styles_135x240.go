package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 135x240 panels (portrait).

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoSlow135x240},
}

func buildMonoSlow135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow135x240BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow135x240Bar},
}

func buildMonoSlow135x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow135x240NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow135x240Needle},
}

func buildMonoSlow135x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast135x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoFast135x240},
}

func buildMonoFast135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast135x240BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast135x240Bar},
}

func buildMonoFast135x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast135x240NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast135x240Needle},
}

func buildMonoFast135x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow135x240},
}

func buildGrayscaleSlow135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow135x240BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Bar},
}

func buildGrayscaleSlow135x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow135x240NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Needle},
}

func buildGrayscaleSlow135x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast135x240},
}

func buildGrayscaleFast135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast135x240BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Bar},
}

func buildGrayscaleFast135x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast135x240NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast135x240Needle},
}

func buildGrayscaleFast135x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildColorSlow135x240},
}

func buildColorSlow135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow135x240BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow135x240Bar},
}

func buildColorSlow135x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow135x240NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow135x240Needle},
}

func buildColorSlow135x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{BuildFn: buildColorFast135x240},
}

func buildColorFast135x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast135x240BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast135x240Bar},
}

func buildColorFast135x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast135x240NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast135x240Needle},
}

func buildColorFast135x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
