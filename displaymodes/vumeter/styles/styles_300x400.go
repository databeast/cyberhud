package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 300x400 panels (portrait e-paper).

var MonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildMonoSlow300x400},
}

func buildMonoSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow300x400BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow300x400Bar},
}

func buildMonoSlow300x400Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow300x400NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow300x400Needle},
}

func buildMonoSlow300x400Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast300x400Style = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400},
	p:  Params{BuildFn: buildMonoFast300x400},
}

func buildMonoFast300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast300x400BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast300x400Bar},
}

func buildMonoFast300x400Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast300x400NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast300x400Needle},
}

func buildMonoFast300x400Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleSlow300x400},
}

func buildGrayscaleSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow300x400BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Bar},
}

func buildGrayscaleSlow300x400Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow300x400NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Needle},
}

func buildGrayscaleSlow300x400Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast300x400Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleFast300x400},
}

func buildGrayscaleFast300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast300x400BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast300x400Bar},
}

func buildGrayscaleFast300x400Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast300x400NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast300x400Needle},
}

func buildGrayscaleFast300x400Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildColorSlow300x400},
}

func buildColorSlow300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow300x400BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow300x400Bar},
}

func buildColorSlow300x400Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow300x400NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow300x400Needle},
}

func buildColorSlow300x400Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast300x400Style = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400},
	p:  Params{BuildFn: buildColorFast300x400},
}

func buildColorFast300x400(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast300x400BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast300x400Bar},
}

func buildColorFast300x400Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast300x400NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast300x400Needle},
}

func buildColorFast300x400Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
