package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 176x264 panels.

var MonoSlow176x264Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildMonoSlow176x264},
}

// buildMonoSlow176x264 builds mono-slow-176x264: the device list on a 1-bit slow panel.
func buildMonoSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast176x264Style = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264},
	p:  Params{BuildFn: buildMonoFast176x264},
}

// buildMonoFast176x264 builds mono-fast-176x264: the device list on a 1-bit fast panel.
func buildMonoFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleSlow176x264},
}

// buildGrayscaleSlow176x264 builds grayscale-slow-176x264: the device list on a grayscale slow panel.
func buildGrayscaleSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast176x264Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleFast176x264},
}

// buildGrayscaleFast176x264 builds grayscale-fast-176x264: the device list on a grayscale fast panel.
func buildGrayscaleFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildColorSlow176x264},
}

// buildColorSlow176x264 builds color-slow-176x264: the device list on a color slow panel.
func buildColorSlow176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast176x264Style = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264},
	p:  Params{BuildFn: buildColorFast176x264},
}

// buildColorFast176x264 builds color-fast-176x264: the device list on a color fast panel.
func buildColorFast176x264(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
