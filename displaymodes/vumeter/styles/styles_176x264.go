package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 176x264 panels (portrait e-paper).

var MonoSlow176x264Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildMonoSlow176x264},
}

func buildMonoSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow176x264BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow176x264Bar},
}

func buildMonoSlow176x264Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow176x264NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow176x264Needle},
}

func buildMonoSlow176x264Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast176x264Style = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264},
	p:  Params{BuildFn: buildMonoFast176x264},
}

func buildMonoFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast176x264BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast176x264Bar},
}

func buildMonoFast176x264Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast176x264NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast176x264Needle},
}

func buildMonoFast176x264Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleSlow176x264},
}

func buildGrayscaleSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow176x264BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Bar},
}

func buildGrayscaleSlow176x264Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow176x264NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Needle},
}

func buildGrayscaleSlow176x264Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast176x264Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleFast176x264},
}

func buildGrayscaleFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast176x264BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast176x264Bar},
}

func buildGrayscaleFast176x264Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast176x264NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast176x264Needle},
}

func buildGrayscaleFast176x264Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildColorSlow176x264},
}

func buildColorSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow176x264BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow176x264Bar},
}

func buildColorSlow176x264Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow176x264NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow176x264Needle},
}

func buildColorSlow176x264Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast176x264Style = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264},
	p:  Params{BuildFn: buildColorFast176x264},
}

func buildColorFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast176x264BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast176x264Bar},
}

func buildColorFast176x264Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast176x264NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast176x264Needle},
}

func buildColorFast176x264Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
