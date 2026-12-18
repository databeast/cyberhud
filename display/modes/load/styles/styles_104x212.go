package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 104x212 panels (portrait).

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleSlow104x212},
}

func buildGrayscaleSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildColorSlow104x212},
}

func buildColorSlow104x212(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
