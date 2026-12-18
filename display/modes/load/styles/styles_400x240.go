package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 400x240 panels (landscape).

var MonoFast400x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240},
	p:  Params{BuildFn: buildMonoFast400x240},
}

func buildMonoFast400x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
