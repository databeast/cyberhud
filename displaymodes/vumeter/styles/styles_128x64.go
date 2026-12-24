package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 128x64 panels (landscape).

var MonoSlow128x64Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoSlow128x64},
}

func buildMonoSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x64BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow128x64Bar},
}

func buildMonoSlow128x64Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow128x64NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow128x64Needle},
}

func buildMonoSlow128x64Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoFast128x64},
}

func buildMonoFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast128x64BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast128x64Bar},
}

func buildMonoFast128x64Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast128x64NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast128x64Needle},
}

func buildMonoFast128x64Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleSlow128x64},
}

func buildGrayscaleSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x64BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Bar},
}

func buildGrayscaleSlow128x64Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x64NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Needle},
}

func buildGrayscaleSlow128x64Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleFast128x64},
}

func buildGrayscaleFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x64BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Bar},
}

func buildGrayscaleFast128x64Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast128x64NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast128x64Needle},
}

func buildGrayscaleFast128x64Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildColorSlow128x64},
}

func buildColorSlow128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x64BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow128x64Bar},
}

func buildColorSlow128x64Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow128x64NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow128x64Needle},
}

func buildColorSlow128x64Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast128x64Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64},
	p:  Params{BuildFn: buildColorFast128x64},
}

func buildColorFast128x64(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast128x64BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast128x64Bar},
}

func buildColorFast128x64Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast128x64NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast128x64Needle},
}

func buildColorFast128x64Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
