package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 296x128 panels.

var MonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds the mono-slow-296x128 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow296x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoFast296x128},
}

// buildMonoFast296x128 builds the mono-fast-296x128 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast296x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow296x128},
}

// buildGrayscaleSlow296x128 builds the grayscale-slow-296x128 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow296x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast296x128},
}

// buildGrayscaleFast296x128 builds the grayscale-fast-296x128 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast296x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildColorSlow296x128},
}

// buildColorSlow296x128 builds the color-slow-296x128 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow296x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
	p:  Params{BuildFn: buildColorFast296x128},
}

// buildColorFast296x128 builds the color-fast-296x128 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast296x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
