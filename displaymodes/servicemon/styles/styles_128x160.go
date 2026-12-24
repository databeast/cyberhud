package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 128x160 panels.

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoSlow128x160},
}

// buildMonoSlow128x160 builds the mono-slow-128x160 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160},
	p:  Params{BuildFn: buildMonoFast128x160},
}

// buildMonoFast128x160 builds the mono-fast-128x160 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow128x160},
}

// buildGrayscaleSlow128x160 builds the grayscale-slow-128x160 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast128x160},
}

// buildGrayscaleFast128x160 builds the grayscale-fast-128x160 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildColorSlow128x160},
}

// buildColorSlow128x160 builds the color-slow-128x160 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{BuildFn: buildColorFast128x160},
}

// buildColorFast128x160 builds the color-fast-128x160 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast128x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
