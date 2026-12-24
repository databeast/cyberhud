package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 212x104 panels.

var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoSlow212x104},
}

// buildMonoSlow212x104 builds the mono-slow-212x104 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast212x104Style = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoFast212x104},
}

// buildMonoFast212x104 builds the mono-fast-212x104 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleSlow212x104},
}

// buildGrayscaleSlow212x104 builds the grayscale-slow-212x104 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast212x104Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleFast212x104},
}

// buildGrayscaleFast212x104 builds the grayscale-fast-212x104 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildColorSlow212x104},
}

// buildColorSlow212x104 builds the color-slow-212x104 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast212x104Style = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
	p:  Params{BuildFn: buildColorFast212x104},
}

// buildColorFast212x104 builds the color-fast-212x104 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast212x104(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
