package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 320x480 panels (portrait).

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildMonoSlow320x480},
}

func buildMonoSlow320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow320x480BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow320x480Bar},
}

func buildMonoSlow320x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow320x480NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow320x480Needle},
}

func buildMonoSlow320x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast320x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480},
	p:  Params{BuildFn: buildMonoFast320x480},
}

func buildMonoFast320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast320x480BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast320x480Bar},
}

func buildMonoFast320x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast320x480NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast320x480Needle},
}

func buildMonoFast320x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow320x480},
}

func buildGrayscaleSlow320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x480BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Bar},
}

func buildGrayscaleSlow320x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow320x480NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Needle},
}

func buildGrayscaleSlow320x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast320x480},
}

func buildGrayscaleFast320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast320x480BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Bar},
}

func buildGrayscaleFast320x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast320x480NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast320x480Needle},
}

func buildGrayscaleFast320x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildColorSlow320x480},
}

func buildColorSlow320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow320x480BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow320x480Bar},
}

func buildColorSlow320x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow320x480NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow320x480Needle},
}

func buildColorSlow320x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{BuildFn: buildColorFast320x480},
}

func buildColorFast320x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast320x480BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast320x480Bar},
}

func buildColorFast320x480Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast320x480NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast320x480Needle},
}

func buildColorFast320x480Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
