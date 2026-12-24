package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds mono-slow-264x176: the device list on a 1-bit slow panel.
func buildMonoSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast264x176Style = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoFast264x176},
}

// buildMonoFast264x176 builds mono-fast-264x176: the device list on a 1-bit fast panel.
func buildMonoFast264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds grayscale-slow-264x176: the device list on a grayscale slow panel.
func buildGrayscaleSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast264x176Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleFast264x176},
}

// buildGrayscaleFast264x176 builds grayscale-fast-264x176: the device list on a grayscale fast panel.
func buildGrayscaleFast264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds color-slow-264x176: the device list on a color slow panel.
func buildColorSlow264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast264x176Style = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
	p:  Params{BuildFn: buildColorFast264x176},
}

// buildColorFast264x176 builds color-fast-264x176: the device list on a color fast panel.
func buildColorFast264x176(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
