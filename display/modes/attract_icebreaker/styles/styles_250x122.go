package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// ICE Breaker style declarations for 250x122 panels.

var MonoSlow250x122Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	Params: kit.Params{BuildFn: buildMonoSlow250x122},
})

// buildMonoSlow250x122 builds the mono-slow-250x122 style, 250x122, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow250x122(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast250x122Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoFast, W: 250, H: 122},
	Params: kit.Params{BuildFn: buildMonoFast250x122},
})

// buildMonoFast250x122 builds the mono-fast-250x122 style, 250x122, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast250x122(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow250x122Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	Params: kit.Params{BuildFn: buildGrayscaleSlow250x122},
})

// buildGrayscaleSlow250x122 builds the grayscale-slow-250x122 style, 250x122, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow250x122(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast250x122Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
	Params: kit.Params{BuildFn: buildGrayscaleFast250x122},
})

// buildGrayscaleFast250x122 builds the grayscale-fast-250x122 style, 250x122, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast250x122(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow250x122Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	Params: kit.Params{BuildFn: buildColorSlow250x122},
})

// buildColorSlow250x122 builds the color-slow-250x122 style, 250x122, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow250x122(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast250x122Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorFast, W: 250, H: 122},
	Params: kit.Params{BuildFn: buildColorFast250x122},
})

// buildColorFast250x122 builds the color-fast-250x122 style, 250x122, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast250x122(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
