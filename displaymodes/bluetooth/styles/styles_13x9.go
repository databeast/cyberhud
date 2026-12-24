package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 13x9 panels.

var ColorFast13x9Style = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
	p:  Params{BuildFn: buildColorFast13x9},
}

// buildColorFast13x9 builds color-fast-13x9: the device list on a color fast panel.
func buildColorFast13x9(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
