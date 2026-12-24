package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 128x296 panels (portrait e-paper).

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoSlow128x296},
}

func buildMonoSlow128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow128x296BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow128x296Bar},
}

func buildMonoSlow128x296Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow128x296NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow128x296Needle},
}

func buildMonoSlow128x296Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoFast128x296},
}

func buildMonoFast128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast128x296BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast128x296Bar},
}

func buildMonoFast128x296Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast128x296NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast128x296Needle},
}

func buildMonoFast128x296Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleSlow128x296},
}

func buildGrayscaleSlow128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x296BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Bar},
}

func buildGrayscaleSlow128x296Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow128x296NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Needle},
}

func buildGrayscaleSlow128x296Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleFast128x296},
}

func buildGrayscaleFast128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast128x296BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast128x296Bar},
}

func buildGrayscaleFast128x296Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast128x296NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast128x296Needle},
}

func buildGrayscaleFast128x296Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildColorSlow128x296},
}

func buildColorSlow128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow128x296BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow128x296Bar},
}

func buildColorSlow128x296Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow128x296NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow128x296Needle},
}

func buildColorSlow128x296Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
	p:  Params{BuildFn: buildColorFast128x296},
}

func buildColorFast128x296(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast128x296BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast128x296Bar},
}

func buildColorFast128x296Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast128x296NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast128x296Needle},
}

func buildColorFast128x296Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
