package styles

// Worked examples of the three ways a stemma style can be built. Every style
// has its own Params and its own build function in its styles_<W>x<H>.go file;
// what the function does is that panel's choice.
//
// 1. Run an engine and return its view. This is what every shipped style does:
//
//	func buildMonoFast128x64(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
//		vd := listBuild(snap, ctx, d.p)
//		return vd
//	}
//
// 2. Run an engine, then add to its view. Anything placed here is a sprite or
// a decoration; it must not read a clock or reinterpret the data:
//
//	func buildColorFast480x320(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
//		vd := listBuild(snap, ctx, d.p)
//		vd.Sprites = append(vd.Sprites, myCornerMark(ctx.Hints()))
//		return vd
//	}
//
// 3. Skip the engines and lay the panel out by hand from the snapshot:
//
//	func buildMonoSlow128x32(snap source.Snapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
//		return myOwnStripLayout(snap, ctx)
//	}
//
// A Params knob tunes an engine without code: the poster engine reads
// HeaderText and a style's Decor sets its border frame (see styles_800x480.go).
