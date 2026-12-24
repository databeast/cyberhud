package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 168x144 panels.

var MonoFast168x144Style = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144},
	p:  Params{BuildFn: buildMonoFast168x144},
}

// buildMonoFast168x144 builds mono-fast-168x144: the device list on a 1-bit fast panel.
func buildMonoFast168x144(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
