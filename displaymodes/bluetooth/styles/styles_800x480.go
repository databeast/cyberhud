package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds mono-slow-800x480: the device list on a 1-bit slow panel.
func buildMonoSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoFast800x480},
}

// buildMonoFast800x480 builds mono-fast-800x480: the device list on a 1-bit fast panel.
func buildMonoFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds grayscale-slow-800x480: the device list on a grayscale slow panel.
func buildGrayscaleSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds grayscale-fast-800x480: the device list on a grayscale fast panel.
func buildGrayscaleFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds color-slow-800x480: the device list on a color slow panel.
func buildColorSlow800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds color-fast-800x480: the device list on a color fast panel.
func buildColorFast800x480(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
