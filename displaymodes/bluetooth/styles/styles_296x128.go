package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 296x128 panels.

var MonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds mono-slow-296x128: the device list on a 1-bit slow panel.
func buildMonoSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoFast296x128},
}

// buildMonoFast296x128 builds mono-fast-296x128: the device list on a 1-bit fast panel.
func buildMonoFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow296x128},
}

// buildGrayscaleSlow296x128 builds grayscale-slow-296x128: the device list on a grayscale slow panel.
func buildGrayscaleSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast296x128},
}

// buildGrayscaleFast296x128 builds grayscale-fast-296x128: the device list on a grayscale fast panel.
func buildGrayscaleFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildColorSlow296x128},
}

// buildColorSlow296x128 builds color-slow-296x128: the device list on a color slow panel.
func buildColorSlow296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
	p:  Params{BuildFn: buildColorFast296x128},
}

// buildColorFast296x128 builds color-fast-296x128: the device list on a color fast panel.
func buildColorFast296x128(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
