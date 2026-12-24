package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 128x160 panels (portrait).

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoSlow128x160},
}

func buildMonoSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x160BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow128x160Bar},
}

func buildMonoSlow128x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow128x160NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow128x160Needle},
}

func buildMonoSlow128x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast128x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoFast128x160},
}

func buildMonoFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast128x160BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast128x160Bar},
}

func buildMonoFast128x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast128x160NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast128x160Needle},
}

func buildMonoFast128x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow128x160},
}

func buildGrayscaleSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x160BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Bar},
}

func buildGrayscaleSlow128x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x160NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow128x160Needle},
}

func buildGrayscaleSlow128x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast128x160},
}

func buildGrayscaleFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x160BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Bar},
}

func buildGrayscaleFast128x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast128x160NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast128x160Needle},
}

func buildGrayscaleFast128x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildColorSlow128x160},
}

func buildColorSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x160BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow128x160Bar},
}

func buildColorSlow128x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow128x160NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow128x160Needle},
}

func buildColorSlow128x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{BuildFn: buildColorFast128x160},
}

func buildColorFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast128x160BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast128x160Bar},
}

func buildColorFast128x160Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast128x160NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast128x160Needle},
}

func buildColorFast128x160Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
