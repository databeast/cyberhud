package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 16x8 panels.

var GrayscaleFast16x8Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	p:  Params{BuildFn: buildGrayscaleFast16x8},
}

// buildGrayscaleFast16x8 builds grayscale-fast-16x8: the device list on a grayscale fast panel.
func buildGrayscaleFast16x8(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
