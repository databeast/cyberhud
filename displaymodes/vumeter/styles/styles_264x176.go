package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 264x176 panels (landscape e-paper).

var MonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoSlow264x176},
}

func buildMonoSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow264x176BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow264x176Bar},
}

func buildMonoSlow264x176Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow264x176NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow264x176Needle},
}

func buildMonoSlow264x176Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast264x176Style = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoFast264x176},
}

func buildMonoFast264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast264x176BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast264x176Bar},
}

func buildMonoFast264x176Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast264x176NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast264x176Needle},
}

func buildMonoFast264x176Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleSlow264x176},
}

func buildGrayscaleSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow264x176BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Bar},
}

func buildGrayscaleSlow264x176Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow264x176NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Needle},
}

func buildGrayscaleSlow264x176Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast264x176Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleFast264x176},
}

func buildGrayscaleFast264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast264x176BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast264x176Bar},
}

func buildGrayscaleFast264x176Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast264x176NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast264x176Needle},
}

func buildGrayscaleFast264x176Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildColorSlow264x176},
}

func buildColorSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow264x176BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow264x176Bar},
}

func buildColorSlow264x176Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow264x176NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow264x176Needle},
}

func buildColorSlow264x176Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast264x176Style = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
	p:  Params{BuildFn: buildColorFast264x176},
}

func buildColorFast264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast264x176BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast264x176Bar},
}

func buildColorFast264x176Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast264x176NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast264x176Needle},
}

func buildColorFast264x176Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
