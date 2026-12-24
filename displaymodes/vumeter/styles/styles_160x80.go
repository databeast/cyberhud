package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 160x80 panels (landscape).

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoSlow160x80},
}

func buildMonoSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow160x80BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow160x80Bar},
}

func buildMonoSlow160x80Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow160x80NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow160x80Needle},
}

func buildMonoSlow160x80Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast160x80Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoFast160x80},
}

func buildMonoFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast160x80BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast160x80Bar},
}

func buildMonoFast160x80Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast160x80NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast160x80Needle},
}

func buildMonoFast160x80Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleSlow160x80},
}

func buildGrayscaleSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x80BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Bar},
}

func buildGrayscaleSlow160x80Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x80NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Needle},
}

func buildGrayscaleSlow160x80Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleFast160x80},
}

func buildGrayscaleFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast160x80BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Bar},
}

func buildGrayscaleFast160x80Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast160x80NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast160x80Needle},
}

func buildGrayscaleFast160x80Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildColorSlow160x80},
}

func buildColorSlow160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow160x80BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow160x80Bar},
}

func buildColorSlow160x80Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow160x80NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow160x80Needle},
}

func buildColorSlow160x80Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{BuildFn: buildColorFast160x80},
}

func buildColorFast160x80(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast160x80BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast160x80Bar},
}

func buildColorFast160x80Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast160x80NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast160x80Needle},
}

func buildColorFast160x80Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
