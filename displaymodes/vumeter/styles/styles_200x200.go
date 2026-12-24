package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 200x200 panels (square e-paper).

var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoSlow200x200},
}

func buildMonoSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow200x200BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow200x200Bar},
}

func buildMonoSlow200x200Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow200x200NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow200x200Needle},
}

func buildMonoSlow200x200Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast200x200Style = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoFast200x200},
}

func buildMonoFast200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast200x200BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast200x200Bar},
}

func buildMonoFast200x200Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast200x200NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast200x200Needle},
}

func buildMonoFast200x200Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleSlow200x200},
}

func buildGrayscaleSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow200x200BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Bar},
}

func buildGrayscaleSlow200x200Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow200x200NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Needle},
}

func buildGrayscaleSlow200x200Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast200x200Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleFast200x200},
}

func buildGrayscaleFast200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast200x200BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast200x200Bar},
}

func buildGrayscaleFast200x200Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast200x200NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast200x200Needle},
}

func buildGrayscaleFast200x200Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildColorSlow200x200},
}

func buildColorSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow200x200BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow200x200Bar},
}

func buildColorSlow200x200Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow200x200NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow200x200Needle},
}

func buildColorSlow200x200Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast200x200Style = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
	p:  Params{BuildFn: buildColorFast200x200},
}

func buildColorFast200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast200x200BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast200x200Bar},
}

func buildColorFast200x200Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast200x200NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast200x200Needle},
}

func buildColorFast200x200Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
