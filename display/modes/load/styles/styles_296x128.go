package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 296x128 panels (landscape).

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildColorSlow296x128},
}

func buildColorSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
