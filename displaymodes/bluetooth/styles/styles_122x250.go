package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 122x250 panels.

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds mono-slow-122x250: the device list on a 1-bit slow panel.
func buildMonoSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoFast122x250},
}

// buildMonoFast122x250 builds mono-fast-122x250: the device list on a 1-bit fast panel.
func buildMonoFast122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleSlow122x250},
}

// buildGrayscaleSlow122x250 builds grayscale-slow-122x250: the device list on a grayscale slow panel.
func buildGrayscaleSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleFast122x250},
}

// buildGrayscaleFast122x250 builds grayscale-fast-122x250: the device list on a grayscale fast panel.
func buildGrayscaleFast122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildColorSlow122x250},
}

// buildColorSlow122x250 builds color-slow-122x250: the device list on a color slow panel.
func buildColorSlow122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
	p:  Params{BuildFn: buildColorFast122x250},
}

// buildColorFast122x250 builds color-fast-122x250: the device list on a color fast panel.
func buildColorFast122x250(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
