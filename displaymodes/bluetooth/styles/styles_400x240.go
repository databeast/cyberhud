package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 400x240 panels.

var MonoFast400x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240},
	p:  Params{BuildFn: buildMonoFast400x240},
}

// buildMonoFast400x240 builds mono-fast-400x240: the device list on a 1-bit fast panel.
func buildMonoFast400x240(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
