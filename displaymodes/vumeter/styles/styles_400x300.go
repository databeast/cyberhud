package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 400x300 panels (landscape e-paper).

var MonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildMonoSlow400x300},
}

func buildMonoSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow400x300BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow400x300Bar},
}

func buildMonoSlow400x300Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow400x300NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow400x300Needle},
}

func buildMonoSlow400x300Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast400x300Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300},
	p:  Params{BuildFn: buildMonoFast400x300},
}

func buildMonoFast400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast400x300BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast400x300Bar},
}

func buildMonoFast400x300Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast400x300NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast400x300Needle},
}

func buildMonoFast400x300Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildGrayscaleSlow400x300},
}

func buildGrayscaleSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow400x300BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Bar},
}

func buildGrayscaleSlow400x300Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow400x300NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow400x300Needle},
}

func buildGrayscaleSlow400x300Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast400x300Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300},
	p:  Params{BuildFn: buildGrayscaleFast400x300},
}

func buildGrayscaleFast400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast400x300BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Bar},
}

func buildGrayscaleFast400x300Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast400x300NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast400x300Needle},
}

func buildGrayscaleFast400x300Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildColorSlow400x300},
}

func buildColorSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow400x300BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow400x300Bar},
}

func buildColorSlow400x300Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow400x300NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow400x300Needle},
}

func buildColorSlow400x300Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast400x300Style = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300},
	p:  Params{BuildFn: buildColorFast400x300},
}

func buildColorFast400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast400x300BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast400x300Bar},
}

func buildColorFast400x300Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast400x300NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast400x300Needle},
}

func buildColorFast400x300Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
