package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 64x128 panels.

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoSlow64x128},
}

// buildMonoSlow64x128 builds mono-slow-64x128: the device list on a 1-bit slow panel.
func buildMonoSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoFast64x128},
}

// buildMonoFast64x128 builds mono-fast-64x128: the device list on a 1-bit fast panel.
func buildMonoFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow64x128},
}

// buildGrayscaleSlow64x128 builds grayscale-slow-64x128: the device list on a grayscale slow panel.
func buildGrayscaleSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast64x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast64x128},
}

// buildGrayscaleFast64x128 builds grayscale-fast-64x128: the device list on a grayscale fast panel.
func buildGrayscaleFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildColorSlow64x128},
}

// buildColorSlow64x128 builds color-slow-64x128: the device list on a color slow panel.
func buildColorSlow64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast64x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128},
	p:  Params{BuildFn: buildColorFast64x128},
}

// buildColorFast64x128 builds color-fast-64x128: the device list on a color fast panel.
func buildColorFast64x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
