package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 240x240 panels (square).

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildMonoSlow240x240},
}

func buildMonoSlow240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow240x240BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow240x240Bar},
}

func buildMonoSlow240x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow240x240NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow240x240Needle},
}

func buildMonoSlow240x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast240x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
	p:  Params{BuildFn: buildMonoFast240x240},
}

func buildMonoFast240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast240x240BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast240x240Bar},
}

func buildMonoFast240x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast240x240NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast240x240Needle},
}

func buildMonoFast240x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow240x240},
}

func buildGrayscaleSlow240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x240BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Bar},
}

func buildGrayscaleSlow240x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x240NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Needle},
}

func buildGrayscaleSlow240x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x240},
}

func buildGrayscaleFast240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast240x240BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Bar},
}

func buildGrayscaleFast240x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast240x240NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast240x240Needle},
}

func buildGrayscaleFast240x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildColorSlow240x240},
}

func buildColorSlow240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow240x240BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow240x240Bar},
}

func buildColorSlow240x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow240x240NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow240x240Needle},
}

func buildColorSlow240x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorFast240x240},
}

func buildColorFast240x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast240x240BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast240x240Bar},
}

func buildColorFast240x240Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast240x240NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast240x240Needle},
}

func buildColorFast240x240Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
