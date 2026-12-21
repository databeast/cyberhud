package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 200x200 panels (square).

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleSlow200x200},
}

func buildGrayscaleSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildColorSlow200x200},
}

func buildColorSlow200x200(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
