package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 212x104 panels (landscape e-paper).

var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoSlow212x104},
}

func buildMonoSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow212x104BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow212x104Bar},
}

func buildMonoSlow212x104Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow212x104NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow212x104Needle},
}

func buildMonoSlow212x104Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast212x104Style = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoFast212x104},
}

func buildMonoFast212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast212x104BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast212x104Bar},
}

func buildMonoFast212x104Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast212x104NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast212x104Needle},
}

func buildMonoFast212x104Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleSlow212x104},
}

func buildGrayscaleSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow212x104BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Bar},
}

func buildGrayscaleSlow212x104Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow212x104NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Needle},
}

func buildGrayscaleSlow212x104Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast212x104Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleFast212x104},
}

func buildGrayscaleFast212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast212x104BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast212x104Bar},
}

func buildGrayscaleFast212x104Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast212x104NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast212x104Needle},
}

func buildGrayscaleFast212x104Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildColorSlow212x104},
}

func buildColorSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow212x104BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow212x104Bar},
}

func buildColorSlow212x104Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow212x104NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow212x104Needle},
}

func buildColorSlow212x104Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast212x104Style = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
	p:  Params{BuildFn: buildColorFast212x104},
}

func buildColorFast212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast212x104BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast212x104Bar},
}

func buildColorFast212x104Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast212x104NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast212x104Needle},
}

func buildColorFast212x104Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
