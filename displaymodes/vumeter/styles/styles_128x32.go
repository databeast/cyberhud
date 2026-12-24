package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 128x32 panels (strip).

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoSlow128x32},
}

func buildMonoSlow128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x32BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow128x32Bar},
}

func buildMonoSlow128x32Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow128x32NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow128x32Needle},
}

func buildMonoSlow128x32Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoFast128x32},
}

func buildMonoFast128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast128x32BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast128x32Bar},
}

func buildMonoFast128x32Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast128x32NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast128x32Needle},
}

func buildMonoFast128x32Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildGrayscaleSlow128x32},
}

func buildGrayscaleSlow128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x32BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Bar},
}

func buildGrayscaleSlow128x32Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x32NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow128x32Needle},
}

func buildGrayscaleSlow128x32Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast128x32Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32},
	p:  Params{BuildFn: buildGrayscaleFast128x32},
}

func buildGrayscaleFast128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x32BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast128x32Bar},
}

func buildGrayscaleFast128x32Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast128x32NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast128x32Needle},
}

func buildGrayscaleFast128x32Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
	p:  Params{BuildFn: buildColorSlow128x32},
}

func buildColorSlow128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x32BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow128x32Bar},
}

func buildColorSlow128x32Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow128x32NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow128x32Needle},
}

func buildColorSlow128x32Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast128x32Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32},
	p:  Params{BuildFn: buildColorFast128x32},
}

func buildColorFast128x32(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast128x32BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast128x32Bar},
}

func buildColorFast128x32Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast128x32NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast128x32Needle},
}

func buildColorFast128x32Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
