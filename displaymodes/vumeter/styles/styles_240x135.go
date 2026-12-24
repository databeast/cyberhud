package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// VU meter style declarations for 240x135 panels (landscape).

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoSlow240x135},
}

func buildMonoSlow240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoSlow240x135BarStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "bar"},
	p:  Params{BuildFn: buildMonoSlow240x135Bar},
}

func buildMonoSlow240x135Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoSlow240x135NeedleStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "needle"},
	p:  Params{BuildFn: buildMonoSlow240x135Needle},
}

func buildMonoSlow240x135Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var MonoFast240x135Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoFast240x135},
}

func buildMonoFast240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var MonoFast240x135BarStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135, Sub: "bar"},
	p:  Params{BuildFn: buildMonoFast240x135Bar},
}

func buildMonoFast240x135Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var MonoFast240x135NeedleStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135, Sub: "needle"},
	p:  Params{BuildFn: buildMonoFast240x135Needle},
}

func buildMonoFast240x135Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleSlow240x135},
}

func buildGrayscaleSlow240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x135BarStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Bar},
}

func buildGrayscaleSlow240x135Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleSlow240x135NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Needle},
}

func buildGrayscaleSlow240x135Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

func buildGrayscaleFast240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var GrayscaleFast240x135BarStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "bar"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Bar},
}

func buildGrayscaleFast240x135Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var GrayscaleFast240x135NeedleStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "needle"},
	p:  Params{BuildFn: buildGrayscaleFast240x135Needle},
}

func buildGrayscaleFast240x135Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildColorSlow240x135},
}

func buildColorSlow240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorSlow240x135BarStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "bar"},
	p:  Params{BuildFn: buildColorSlow240x135Bar},
}

func buildColorSlow240x135Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorSlow240x135NeedleStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "needle"},
	p:  Params{BuildFn: buildColorSlow240x135Needle},
}

func buildColorSlow240x135Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}

var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildColorFast240x135},
}

func buildColorFast240x135(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return defaultBuild(snap, ctx, d.p)
}

var ColorFast240x135BarStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "bar"},
	p:  Params{BuildFn: buildColorFast240x135Bar},
}

func buildColorFast240x135Bar(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return barBuild(snap, ctx, d.p)
}

var ColorFast240x135NeedleStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "needle"},
	p:  Params{BuildFn: buildColorFast240x135Needle},
}

func buildColorFast240x135Needle(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return needleBuild(snap, ctx, d.p)
}
