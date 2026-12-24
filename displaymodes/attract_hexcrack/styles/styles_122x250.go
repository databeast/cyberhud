package styles

import "github.com/databeast/cyberhud/display/style"

// Hex Crack style declarations for 122x250 panels.

var MonoSlow122x250Style = Set.Add(def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	Params: params{BuildFn: buildMonoSlow122x250},
})

// buildMonoSlow122x250 builds the mono-slow-122x250 style, 122x250, for
// a 1-bit slow panel: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast122x250Style = Set.Add(def{
	Panel:  style.ID{Cap: style.MonoFast, W: 122, H: 250},
	Params: params{BuildFn: buildMonoFast122x250},
})

// buildMonoFast122x250 builds the mono-fast-122x250 style, 122x250, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250Style = Set.Add(def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	Params: params{BuildFn: buildGrayscaleSlow122x250},
})

// buildGrayscaleSlow122x250 builds the grayscale-slow-122x250 style, 122x250, for
// a grayscale slow panel: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast122x250Style = Set.Add(def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	Params: params{BuildFn: buildGrayscaleFast122x250},
})

// buildGrayscaleFast122x250 builds the grayscale-fast-122x250 style, 122x250, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250Style = Set.Add(def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	Params: params{BuildFn: buildColorSlow122x250},
})

// buildColorSlow122x250 builds the color-slow-122x250 style, 122x250, for
// a color slow panel: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast122x250Style = Set.Add(def{
	Panel:  style.ID{Cap: style.ColorFast, W: 122, H: 250},
	Params: params{BuildFn: buildColorFast122x250},
})

// buildColorFast122x250 builds the color-fast-122x250 style, 122x250, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast122x250(v view, ctx style.StyleContext, d def) style.ViewData {
	vd := stageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
