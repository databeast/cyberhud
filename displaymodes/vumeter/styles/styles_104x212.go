package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 104x212 panels (portrait e-paper).

var MonoSlow104x212Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildMonoSlow104x212},
}

func buildMonoSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow104x212BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow104x212Bar},
}

func buildMonoSlow104x212Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow104x212NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow104x212Needle},
}

func buildMonoSlow104x212Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast104x212Style = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212},
	p:  Params{BuildFn: buildMonoFast104x212},
}

func buildMonoFast104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast104x212BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast104x212Bar},
}

func buildMonoFast104x212Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast104x212NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast104x212Needle},
}

func buildMonoFast104x212Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleSlow104x212},
}

func buildGrayscaleSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow104x212BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Bar},
}

func buildGrayscaleSlow104x212Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow104x212NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Needle},
}

func buildGrayscaleSlow104x212Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast104x212Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleFast104x212},
}

func buildGrayscaleFast104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast104x212BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast104x212Bar},
}

func buildGrayscaleFast104x212Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast104x212NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast104x212Needle},
}

func buildGrayscaleFast104x212Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildColorSlow104x212},
}

func buildColorSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow104x212BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow104x212Bar},
}

func buildColorSlow104x212Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow104x212NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow104x212Needle},
}

func buildColorSlow104x212Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast104x212Style = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212},
	p:  Params{BuildFn: buildColorFast104x212},
}

func buildColorFast104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast104x212BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast104x212Bar},
}

func buildColorFast104x212Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast104x212NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast104x212Needle},
}

func buildColorFast104x212Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
