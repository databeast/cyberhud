package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 800x480 panels (landscape).

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480},
}

func buildMonoSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow800x480BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow800x480Bar},
}

func buildMonoSlow800x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow800x480NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow800x480Needle},
}

func buildMonoSlow800x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoFast800x480},
}

func buildMonoFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast800x480BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast800x480Bar},
}

func buildMonoFast800x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast800x480NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast800x480Needle},
}

func buildMonoFast800x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow800x480},
}

func buildGrayscaleSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow800x480BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Bar},
}

func buildGrayscaleSlow800x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow800x480NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Needle},
}

func buildGrayscaleSlow800x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast800x480},
}

func buildGrayscaleFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast800x480BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Bar},
}

func buildGrayscaleFast800x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast800x480NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast800x480Needle},
}

func buildGrayscaleFast800x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildColorSlow800x480},
}

func buildColorSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow800x480BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow800x480Bar},
}

func buildColorSlow800x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow800x480NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow800x480Needle},
}

func buildColorSlow800x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

func buildColorFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast800x480BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast800x480Bar},
}

func buildColorFast800x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast800x480NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast800x480Needle},
}

func buildColorFast800x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
