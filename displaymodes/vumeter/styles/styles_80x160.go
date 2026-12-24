package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 80x160 panels (portrait).

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

func buildMonoSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow80x160BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow80x160Bar},
}

func buildMonoSlow80x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow80x160NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow80x160Needle},
}

func buildMonoSlow80x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast80x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoFast80x160},
}

func buildMonoFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast80x160BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast80x160Bar},
}

func buildMonoFast80x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast80x160NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast80x160Needle},
}

func buildMonoFast80x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

func buildGrayscaleSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow80x160BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Bar},
}

func buildGrayscaleSlow80x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow80x160NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Needle},
}

func buildGrayscaleSlow80x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

func buildGrayscaleFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast80x160BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Bar},
}

func buildGrayscaleFast80x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast80x160NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast80x160Needle},
}

func buildGrayscaleFast80x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

func buildColorSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow80x160BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow80x160Bar},
}

func buildColorSlow80x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow80x160NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow80x160Needle},
}

func buildColorSlow80x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

func buildColorFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast80x160BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast80x160Bar},
}

func buildColorFast80x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast80x160NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast80x160Needle},
}

func buildColorFast80x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
