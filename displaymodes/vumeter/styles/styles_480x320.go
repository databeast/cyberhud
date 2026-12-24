package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 480x320 panels (landscape).

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoSlow480x320},
}

func buildMonoSlow480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow480x320BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow480x320Bar},
}

func buildMonoSlow480x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow480x320NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow480x320Needle},
}

func buildMonoSlow480x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast480x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoFast480x320},
}

func buildMonoFast480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast480x320BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast480x320Bar},
}

func buildMonoFast480x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast480x320NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast480x320Needle},
}

func buildMonoFast480x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow480x320},
}

func buildGrayscaleSlow480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x320BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Bar},
}

func buildGrayscaleSlow480x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x320NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Needle},
}

func buildGrayscaleSlow480x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast480x320},
}

func buildGrayscaleFast480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast480x320BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Bar},
}

func buildGrayscaleFast480x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast480x320NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast480x320Needle},
}

func buildGrayscaleFast480x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildColorSlow480x320},
}

func buildColorSlow480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow480x320BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow480x320Bar},
}

func buildColorSlow480x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow480x320NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow480x320Needle},
}

func buildColorSlow480x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorFast480x320},
}

func buildColorFast480x320(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast480x320BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast480x320Bar},
}

func buildColorFast480x320Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast480x320NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast480x320Needle},
}

func buildColorFast480x320Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
