package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 212x104 panels (landscape).

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleSlow212x104},
}

func buildGrayscaleSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildColorSlow212x104},
}

func buildColorSlow212x104(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
