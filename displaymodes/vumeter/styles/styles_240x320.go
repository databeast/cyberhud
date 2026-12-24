package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 240x320 panels (portrait).

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoSlow240x320},
}

func buildMonoSlow240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow240x320BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow240x320Bar},
}

func buildMonoSlow240x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow240x320NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow240x320Needle},
}

func buildMonoSlow240x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast240x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoFast240x320},
}

func buildMonoFast240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast240x320BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast240x320Bar},
}

func buildMonoFast240x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast240x320NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast240x320Needle},
}

func buildMonoFast240x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow240x320},
}

func buildGrayscaleSlow240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x320BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Bar},
}

func buildGrayscaleSlow240x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x320NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Needle},
}

func buildGrayscaleSlow240x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast240x320},
}

func buildGrayscaleFast240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast240x320BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Bar},
}

func buildGrayscaleFast240x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast240x320NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast240x320Needle},
}

func buildGrayscaleFast240x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildColorSlow240x320},
}

func buildColorSlow240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow240x320BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow240x320Bar},
}

func buildColorSlow240x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow240x320NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow240x320Needle},
}

func buildColorSlow240x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{BuildFn: buildColorFast240x320},
}

func buildColorFast240x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast240x320BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast240x320Bar},
}

func buildColorFast240x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast240x320NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast240x320Needle},
}

func buildColorFast240x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
