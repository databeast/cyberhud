package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 13x9 LED matrix panels.

var ColorFast13x9Style = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
	p:  Params{BuildFn: buildColorFast13x9},
}

func buildColorFast13x9(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
