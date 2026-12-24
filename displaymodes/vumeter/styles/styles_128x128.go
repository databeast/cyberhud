package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 128x128 panels (square).

var MonoSlow128x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoSlow128x128},
}

func buildMonoSlow128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x128BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow128x128Bar},
}

func buildMonoSlow128x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow128x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow128x128Needle},
}

func buildMonoSlow128x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast128x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoFast128x128},
}

func buildMonoFast128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast128x128BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast128x128Bar},
}

func buildMonoFast128x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast128x128NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast128x128Needle},
}

func buildMonoFast128x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow128x128},
}

func buildGrayscaleSlow128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Bar},
}

func buildGrayscaleSlow128x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Needle},
}

func buildGrayscaleSlow128x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast128x128},
}

func buildGrayscaleFast128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x128BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Bar},
}

func buildGrayscaleFast128x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast128x128NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast128x128Needle},
}

func buildGrayscaleFast128x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow128x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildColorSlow128x128},
}

func buildColorSlow128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x128BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow128x128Bar},
}

func buildColorSlow128x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow128x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow128x128Needle},
}

func buildColorSlow128x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast128x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
	p:  Params{BuildFn: buildColorFast128x128},
}

func buildColorFast128x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast128x128BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast128x128Bar},
}

func buildColorFast128x128Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast128x128NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast128x128Needle},
}

func buildColorFast128x128Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
