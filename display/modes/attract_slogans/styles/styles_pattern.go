package styles

// How slogans styles are declared.
//
// # The pattern
//
// Every supported resolution has its own file, styles_<W>x<H>.go, holding one
// declaration (a def) and one build function per capability at that size. A
// def and its function are the unit of change: editing one panel's look
// touches that pair in one file and nothing else. There are two ways to change
// a panel, and they combine.
//
// 1. Tune the shared engine through Params. Every build function runs the
// adaptive engine, billboardBuild (billboard.go), with its def's Params. The
// knobs are Form, MaxScale and Decor (see core.go). For example, to keep a
// wide strip scrolling even for slogans that would fit wrapped:
//
//	var ColorFast128x32Style = def{
//		name: "color-fast-128x32",
//		reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.ColorFast},
//		p:    Params{BuildFn: buildColorFast128x32, Form: FormMarquee},
//	}
//
// 2. Write code in the build function. Each function calls the engine first
// and returns its view; anything after that call is this panel's own. Add to
// the view the engine built:
//
//	func buildColorFast800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
//		vd := billboardBuild(snap, pol, ctx, d.p)
//		// A big panel has room for corner brackets.
//		if b := greeble.Brackets(greeble.BracketsConfig{Bounds: image.Rect(0, 0, 800, 480), Inset: 12}, frameTime(ctx)); b != nil {
//			vd.Sprites = append(vd.Sprites, *b)
//		}
//		return vd
//	}
//
// or skip the engine and lay the panel out entirely by hand.
//
// Every animated string, fade and progress value arrives already resolved in
// snap.Frame (the mode's animator owns timing), so custom code only places
// things; it never reads a clock.
//
// # Naming
//
// A def is named "<capability>-<W>x<H>" and its function is the same name in
// camel case with a "build" prefix: "color-fast-240x240" is built by
// buildColorFast240x240. Style names are user-visible (policy, panel aliases),
// so never rename one.
