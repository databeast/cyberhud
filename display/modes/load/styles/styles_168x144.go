package styles

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// Load style declarations for 168x144 panels (landscape).

var MonoFast168x144Style = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144},
	p:  Params{BuildFn: buildMonoFast168x144},
}

func buildMonoFast168x144(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	return strainListBuild(snap, ctx, d.p)
}
