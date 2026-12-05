package styles

// How hacking styles are declared.
//
// Every supported resolution has its own file, styles_<W>x<H>.go, holding one
// declaration (a def) and one build function per capability at that size. A
// def and its function are the unit of change: editing one panel's look
// touches that pair in one file and nothing else.
//
// Each build function calls the engine, stageBuild (stage.go), first and
// returns its view; anything after that call is this panel's own. For example,
// to put corner brackets on a big panel:
//
//	func buildColorFast800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
//		vd := stageBuild(snap, pol, ctx, d.p)
//		// A big panel has room for corner brackets.
//		return vd
//	}
//
// The scenes themselves are drawn in the scenes package, sized to the panel
// from the canvas they are given; a style does not draw them, it places the
// finished picture and chooses which effects the panel gets.
