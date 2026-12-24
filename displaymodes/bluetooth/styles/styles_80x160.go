package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 80x160 panels.

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

// buildMonoSlow80x160 builds mono-slow-80x160: the device list on a 1-bit slow panel.
func buildMonoSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast80x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoFast80x160},
}

// buildMonoFast80x160 builds mono-fast-80x160: the device list on a 1-bit fast panel.
func buildMonoFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

// buildGrayscaleSlow80x160 builds grayscale-slow-80x160: the device list on a grayscale slow panel.
func buildGrayscaleSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds grayscale-fast-80x160: the device list on a grayscale fast panel.
func buildGrayscaleFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

// buildColorSlow80x160 builds color-slow-80x160: the device list on a color slow panel.
func buildColorSlow80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds color-fast-80x160: the device list on a color fast panel.
func buildColorFast80x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
