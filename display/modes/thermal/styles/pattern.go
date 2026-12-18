package styles

// How thermal styles are declared.
//
// # The pattern
//
// Every supported resolution has its own file, styles_<W>x<H>.go, holding one
// declaration (a def) and one build function per style at that size. A def and
// its function are the unit of change: editing one panel's look touches that
// pair in one file and nothing else.
//
// Every style is a layout variant of its resolution; there is no plain
// "<capability>-<W>x<H>" style. Each capability at a resolution has a main
// variant (thermometer on portrait panels, overview elsewhere, minimal on
// panels too small for either) and sub-styles: the other layouts that suit the
// panel's shape. The main variant is registered first in its group in
// registry.go, so it wins fitness ties when no style is configured. A style
// builds through its layout engine:
//
//	var ColorFast240x320SparkStyle = def{
//		id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "spark"},
//		p:  Params{BuildFn: buildColorFast240x320Spark},
//	}
//
//	func buildColorFast240x320Spark(v source.View, ctx style.StyleContext, d def) style.ViewData {
//		return buildPortraitSparkStyle(v, ctx, d)
//	}
//
// The view arrives resolved: the readings and the policy settings that shape
// them (thresholds, unit, palette). A style never reads the policy.
//
// To change one panel, edit its build function: call the engine and adjust the
// view it returns, or skip the engine and lay the panel out by hand.
//
// # Engines
//
// The layout engines are the style_<layout>.go files: overview, detail, graph,
// timegraph, compact, minimal, and the portrait_*
// variants (thermometer, spark, heatmap, leds, avg_thermo). Each exposes a
// build<Layout>Style function with the BuildFn signature.
//
// # Naming
//
// A def's style.ID is its capability, size and variant; the name
// "<capability>-<W>x<H>-<variant>" is derived from it, and its function is the
// same name in camel case with a "build" prefix: "color-fast-240x320-spark" is
// built by buildColorFast240x320Spark. Style names are user-visible (policy,
// panel aliases), so never change an ID. New styles are registered in
// registry.go.
