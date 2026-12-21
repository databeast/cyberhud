package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 64x128 panels (portrait).

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoSlow64x128},
}

func buildMonoSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoFast64x128},
}

func buildMonoFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow64x128},
}

func buildGrayscaleSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildColorSlow64x128},
}

func buildColorSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
