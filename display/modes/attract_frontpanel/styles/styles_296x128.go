package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Front Panel style declarations for 296x128 panels.

var MonoSlow296x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	Params: kit.Params{BuildFn: buildMonoSlow296x128},
})

// buildMonoSlow296x128 builds the mono-slow-296x128 style, 296x128, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow296x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast296x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoFast, W: 296, H: 128},
	Params: kit.Params{BuildFn: buildMonoFast296x128},
})

// buildMonoFast296x128 builds the mono-fast-296x128 style, 296x128, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast296x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	Params: kit.Params{BuildFn: buildGrayscaleSlow296x128},
})

// buildGrayscaleSlow296x128 builds the grayscale-slow-296x128 style, 296x128, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow296x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast296x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	Params: kit.Params{BuildFn: buildGrayscaleFast296x128},
})

// buildGrayscaleFast296x128 builds the grayscale-fast-296x128 style, 296x128, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast296x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	Params: kit.Params{BuildFn: buildColorSlow296x128},
})

// buildColorSlow296x128 builds the color-slow-296x128 style, 296x128, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow296x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast296x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorFast, W: 296, H: 128},
	Params: kit.Params{BuildFn: buildColorFast296x128},
})

// buildColorFast296x128 builds the color-fast-296x128 style, 296x128, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast296x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
