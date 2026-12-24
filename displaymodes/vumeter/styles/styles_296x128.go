package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 296x128 panels (landscape e-paper).

var MonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoSlow296x128},
}

func buildMonoSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow296x128BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow296x128Bar},
}

func buildMonoSlow296x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow296x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow296x128Needle},
}

func buildMonoSlow296x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoFast296x128},
}

func buildMonoFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast296x128BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast296x128Bar},
}

func buildMonoFast296x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast296x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast296x128Needle},
}

func buildMonoFast296x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow296x128},
}

func buildGrayscaleSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow296x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Bar},
}

func buildGrayscaleSlow296x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow296x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Needle},
}

func buildGrayscaleSlow296x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast296x128},
}

func buildGrayscaleFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast296x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast296x128Bar},
}

func buildGrayscaleFast296x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast296x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast296x128Needle},
}

func buildGrayscaleFast296x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildColorSlow296x128},
}

func buildColorSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow296x128BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow296x128Bar},
}

func buildColorSlow296x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow296x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow296x128Needle},
}

func buildColorSlow296x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
	p:  Params{BuildFn: buildColorFast296x128},
}

func buildColorFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast296x128BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast296x128Bar},
}

func buildColorFast296x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast296x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast296x128Needle},
}

func buildColorFast296x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
