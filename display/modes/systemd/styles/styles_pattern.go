package styles

// How systemd styles are declared.
//
// # The pattern
//
// Every supported resolution has its own file, styles_<W>x<H>.go, holding one
// declaration (a def) and one build function per capability at that size. A
// def and its function are the unit of change: editing one panel's look
// touches that pair in one file and nothing else. There are two ways
// to change a panel, and they combine.
//
// 1. Tune the shared engine through Params. Every build function runs the
// adaptive engine, ladderBuild (ladder.go), with its def's Params. The knobs
// are Form, MaxTier, NoChrome and Decor (see core.go). For example, to keep a
// large e-paper panel calm and force the compact form:
//
//	var MonoSlow800x480Style = def{
//		name: "mono-slow-800x480",
//		reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
//		p:    Params{BuildFn: buildMonoSlow800x480, Form: FormFocus, Decor: wallpaper.Use(wallpaper.None)},
//	}
//
// 2. Write code in the build function. Each function calls the engine first
// and returns its view; anything after that call is this panel's own. Add to
// the view the engine built:
//
//	func buildColorFast800x480(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
//		vd := ladderBuild(snap, pol, ctx, d.p)
//		// A wide panel has room for a stage-pip strip along the bottom.
//		band := image.Rect(0, 456, 800, 476)
//		if s := stagePips(snap.Frame, band, ladderDone, ladderDone, ladderFailed, 16); s != nil {
//			vd.Sprites = append(vd.Sprites, *s)
//		}
//		return vd
//	}
//
// or skip the engine and lay the panel out entirely by hand:
//
//	func buildMonoFast128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
//		return myOwnStripLayout(snap, pol, ctx)
//	}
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
