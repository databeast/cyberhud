package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 160x128 panels (landscape).

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoSlow160x128},
}

func buildMonoSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow160x128BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow160x128Bar},
}

func buildMonoSlow160x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow160x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow160x128Needle},
}

func buildMonoSlow160x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast160x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoFast160x128},
}

func buildMonoFast160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast160x128BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast160x128Bar},
}

func buildMonoFast160x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast160x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast160x128Needle},
}

func buildMonoFast160x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow160x128},
}

func buildGrayscaleSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Bar},
}

func buildGrayscaleSlow160x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Needle},
}

func buildGrayscaleSlow160x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast160x128},
}

func buildGrayscaleFast160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast160x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Bar},
}

func buildGrayscaleFast160x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast160x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast160x128Needle},
}

func buildGrayscaleFast160x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildColorSlow160x128},
}

func buildColorSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow160x128BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow160x128Bar},
}

func buildColorSlow160x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow160x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow160x128Needle},
}

func buildColorSlow160x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildColorFast160x128},
}

func buildColorFast160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast160x128BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast160x128Bar},
}

func buildColorFast160x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast160x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast160x128Needle},
}

func buildColorFast160x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
