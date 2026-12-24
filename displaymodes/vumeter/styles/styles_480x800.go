package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 480x800 panels (portrait).

var MonoSlow480x800Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildMonoSlow480x800},
}

func buildMonoSlow480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow480x800BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow480x800Bar},
}

func buildMonoSlow480x800Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow480x800NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow480x800Needle},
}

func buildMonoSlow480x800Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast480x800Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800},
	p:  Params{BuildFn: buildMonoFast480x800},
}

func buildMonoFast480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast480x800BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast480x800Bar},
}

func buildMonoFast480x800Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast480x800NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast480x800Needle},
}

func buildMonoFast480x800Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleSlow480x800},
}

func buildGrayscaleSlow480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x800BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Bar},
}

func buildGrayscaleSlow480x800Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow480x800NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Needle},
}

func buildGrayscaleSlow480x800Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleFast480x800},
}

func buildGrayscaleFast480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast480x800BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Bar},
}

func buildGrayscaleFast480x800Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast480x800NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast480x800Needle},
}

func buildGrayscaleFast480x800Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildColorSlow480x800},
}

func buildColorSlow480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow480x800BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow480x800Bar},
}

func buildColorSlow480x800Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow480x800NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow480x800Needle},
}

func buildColorSlow480x800Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{BuildFn: buildColorFast480x800},
}

func buildColorFast480x800(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast480x800BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast480x800Bar},
}

func buildColorFast480x800Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast480x800NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast480x800Needle},
}

func buildColorFast480x800Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
