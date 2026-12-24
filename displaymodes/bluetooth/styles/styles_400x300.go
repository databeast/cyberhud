package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 400x300 panels.

var MonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds mono-slow-400x300: the device list on a 1-bit slow panel.
func buildMonoSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast400x300Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300},
	p:  Params{BuildFn: buildMonoFast400x300},
}

// buildMonoFast400x300 builds mono-fast-400x300: the device list on a 1-bit fast panel.
func buildMonoFast400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildGrayscaleSlow400x300},
}

// buildGrayscaleSlow400x300 builds grayscale-slow-400x300: the device list on a grayscale slow panel.
func buildGrayscaleSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast400x300Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300},
	p:  Params{BuildFn: buildGrayscaleFast400x300},
}

// buildGrayscaleFast400x300 builds grayscale-fast-400x300: the device list on a grayscale fast panel.
func buildGrayscaleFast400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildColorSlow400x300},
}

// buildColorSlow400x300 builds color-slow-400x300: the device list on a color slow panel.
func buildColorSlow400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast400x300Style = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300},
	p:  Params{BuildFn: buildColorFast400x300},
}

// buildColorFast400x300 builds color-fast-400x300: the device list on a color fast panel.
func buildColorFast400x300(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
