package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 250x122 panels (landscape e-paper).

var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildMonoSlow250x122},
}

func buildMonoSlow250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow250x122BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow250x122Bar},
}

func buildMonoSlow250x122Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow250x122NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow250x122Needle},
}

func buildMonoSlow250x122Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast250x122Style = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
	p:  Params{BuildFn: buildMonoFast250x122},
}

func buildMonoFast250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast250x122BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast250x122Bar},
}

func buildMonoFast250x122Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast250x122NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast250x122Needle},
}

func buildMonoFast250x122Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleSlow250x122},
}

func buildGrayscaleSlow250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow250x122BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Bar},
}

func buildGrayscaleSlow250x122Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow250x122NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Needle},
}

func buildGrayscaleSlow250x122Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast250x122Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleFast250x122},
}

func buildGrayscaleFast250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast250x122BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast250x122Bar},
}

func buildGrayscaleFast250x122Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast250x122NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast250x122Needle},
}

func buildGrayscaleFast250x122Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildColorSlow250x122},
}

func buildColorSlow250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow250x122BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow250x122Bar},
}

func buildColorSlow250x122Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow250x122NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow250x122Needle},
}

func buildColorSlow250x122Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast250x122Style = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
	p:  Params{BuildFn: buildColorFast250x122},
}

func buildColorFast250x122(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast250x122BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast250x122Bar},
}

func buildColorFast250x122Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast250x122NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast250x122Needle},
}

func buildColorFast250x122Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
