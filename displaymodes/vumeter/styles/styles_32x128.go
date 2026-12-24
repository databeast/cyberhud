package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 32x128 panels (portrait strip).

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoSlow32x128},
}

func buildMonoSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow32x128BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow32x128Bar},
}

func buildMonoSlow32x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow32x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow32x128Needle},
}

func buildMonoSlow32x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoFast32x128},
}

func buildMonoFast32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast32x128BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast32x128Bar},
}

func buildMonoFast32x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast32x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast32x128Needle},
}

func buildMonoFast32x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow32x128},
}

func buildGrayscaleSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow32x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Bar},
}

func buildGrayscaleSlow32x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow32x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Needle},
}

func buildGrayscaleSlow32x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast32x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast32x128},
}

func buildGrayscaleFast32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast32x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast32x128Bar},
}

func buildGrayscaleFast32x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast32x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast32x128Needle},
}

func buildGrayscaleFast32x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildColorSlow32x128},
}

func buildColorSlow32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow32x128BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow32x128Bar},
}

func buildColorSlow32x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow32x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow32x128Needle},
}

func buildColorSlow32x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast32x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128},
	p:  Params{BuildFn: buildColorFast32x128},
}

func buildColorFast32x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast32x128BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast32x128Bar},
}

func buildColorFast32x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast32x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast32x128Needle},
}

func buildColorFast32x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
