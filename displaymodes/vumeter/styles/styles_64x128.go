package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 64x128 panels (portrait).

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoSlow64x128},
}

func buildMonoSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow64x128BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow64x128Bar},
}

func buildMonoSlow64x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow64x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow64x128Needle},
}

func buildMonoSlow64x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoFast64x128},
}

func buildMonoFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast64x128BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast64x128Bar},
}

func buildMonoFast64x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast64x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast64x128Needle},
}

func buildMonoFast64x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow64x128},
}

func buildGrayscaleSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow64x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Bar},
}

func buildGrayscaleSlow64x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow64x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Needle},
}

func buildGrayscaleSlow64x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast64x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast64x128},
}

func buildGrayscaleFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast64x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast64x128Bar},
}

func buildGrayscaleFast64x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast64x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast64x128Needle},
}

func buildGrayscaleFast64x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildColorSlow64x128},
}

func buildColorSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow64x128BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow64x128Bar},
}

func buildColorSlow64x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow64x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow64x128Needle},
}

func buildColorSlow64x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast64x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128},
	p:  Params{BuildFn: buildColorFast64x128},
}

func buildColorFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast64x128BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast64x128Bar},
}

func buildColorFast64x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast64x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast64x128Needle},
}

func buildColorFast64x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
