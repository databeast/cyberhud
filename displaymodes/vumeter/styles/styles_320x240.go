package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 320x240 panels (landscape).

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoSlow320x240},
}

func buildMonoSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow320x240BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow320x240Bar},
}

func buildMonoSlow320x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow320x240NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow320x240Needle},
}

func buildMonoSlow320x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoFast320x240},
}

func buildMonoFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast320x240BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast320x240Bar},
}

func buildMonoFast320x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast320x240NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast320x240Needle},
}

func buildMonoFast320x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow320x240},
}

func buildGrayscaleSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x240BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Bar},
}

func buildGrayscaleSlow320x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x240NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Needle},
}

func buildGrayscaleSlow320x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast320x240},
}

func buildGrayscaleFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast320x240BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Bar},
}

func buildGrayscaleFast320x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast320x240NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast320x240Needle},
}

func buildGrayscaleFast320x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildColorSlow320x240},
}

func buildColorSlow320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow320x240BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow320x240Bar},
}

func buildColorSlow320x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow320x240NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow320x240Needle},
}

func buildColorSlow320x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{BuildFn: buildColorFast320x240},
}

func buildColorFast320x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast320x240BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast320x240Bar},
}

func buildColorFast320x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast320x240NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast320x240Needle},
}

func buildColorFast320x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
