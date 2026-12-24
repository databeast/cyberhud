package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// Bluetooth style declarations for 128x160 panels.

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoSlow128x160},
}

// buildMonoSlow128x160 builds mono-slow-128x160: the device list on a 1-bit slow panel.
func buildMonoSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoFast128x160},
}

// buildMonoFast128x160 builds mono-fast-128x160: the device list on a 1-bit fast panel.
func buildMonoFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow128x160},
}

// buildGrayscaleSlow128x160 builds grayscale-slow-128x160: the device list on a grayscale slow panel.
func buildGrayscaleSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast128x160},
}

// buildGrayscaleFast128x160 builds grayscale-fast-128x160: the device list on a grayscale fast panel.
func buildGrayscaleFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildColorSlow128x160},
}

// buildColorSlow128x160 builds color-slow-128x160: the device list on a color slow panel.
func buildColorSlow128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{BuildFn: buildColorFast128x160},
}

// buildColorFast128x160 builds color-fast-128x160: the device list on a color fast panel.
func buildColorFast128x160(snap source.Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
