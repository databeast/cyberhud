package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 160x128 panels (landscape).

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoSlow160x128},
}

func buildMonoSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow160x128},
}

func buildGrayscaleSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast160x128},
}

func buildGrayscaleFast160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildColorSlow160x128},
}

func buildColorSlow160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildColorFast160x128},
}

func buildColorFast160x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
