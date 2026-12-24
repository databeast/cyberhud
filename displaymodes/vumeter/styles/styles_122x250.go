package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 122x250 panels (portrait e-paper).

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoSlow122x250},
}

func buildMonoSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow122x250BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow122x250Bar},
}

func buildMonoSlow122x250Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow122x250NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow122x250Needle},
}

func buildMonoSlow122x250Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoFast122x250},
}

func buildMonoFast122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast122x250BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast122x250Bar},
}

func buildMonoFast122x250Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast122x250NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast122x250Needle},
}

func buildMonoFast122x250Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleSlow122x250},
}

func buildGrayscaleSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow122x250BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Bar},
}

func buildGrayscaleSlow122x250Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow122x250NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Needle},
}

func buildGrayscaleSlow122x250Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleFast122x250},
}

func buildGrayscaleFast122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast122x250BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast122x250Bar},
}

func buildGrayscaleFast122x250Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast122x250NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast122x250Needle},
}

func buildGrayscaleFast122x250Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildColorSlow122x250},
}

func buildColorSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow122x250BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow122x250Bar},
}

func buildColorSlow122x250Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow122x250NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow122x250Needle},
}

func buildColorSlow122x250Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
	p:  Params{BuildFn: buildColorFast122x250},
}

func buildColorFast122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast122x250BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast122x250Bar},
}

func buildColorFast122x250Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast122x250NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast122x250Needle},
}

func buildColorFast122x250Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
