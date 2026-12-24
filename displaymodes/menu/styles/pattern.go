package styles

// How menu styles are declared.
//
// # The pattern
//
// Every supported resolution has its own file, styles_<W>x<H>.go, holding one
// declaration (a def) and one build function per capability at that size: all
// six of mono, grayscale and color, each fast and slow. A def and its function
// are the unit of change: editing one panel's look touches that pair in one
// file and nothing else.
//
// Every build function runs listBuild (list.go), the base look, first and
// returns its view; that is the default, not a requirement. A panel can be
// changed alone in three ways: tune its Params (Decor), add its own calls after
// listBuild, or ignore listBuild and lay itself out from scratch.
//
// 1. Tune the declaration through Params. For example, to draw a border frame
// around a panel's list:
//
//	var ColorFast240x240Style = def{
//		id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
//		p:  Params{BuildFn: buildColorFast240x240, Decor: border.On("sharp")},
//	}
//
// 2. Write code in the build function. Anything after the listBuild call is
// this panel's own:
//
//	func buildColorFast240x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
//		vd := listBuild(snap, ctx, d)
//		vd.Text.PaddingPct = 4
//		return vd
//	}
//
// or skip listBuild and lay the panel out entirely by hand, building the rows
// with ctx.LayoutRows or placing them yourself.
//
// The snapshot arrives resolved: the entries, the cursor and the first
// visible row. Menu's styles read no policy and no clock; they only place
// things. listBuild hands the renderer rows with no solved geometry, and the
// renderer windows them by the cursor and first visible row.
//
// No def declares a text minimum on purpose, so tiny panels are not rejected
// for being too small to hold a menu.
//
// # Naming
//
// A def's style.ID is its capability and size; the name "<capability>-<W>x<H>"
// is derived from it, and its function is the same name in camel case with a
// "build" prefix: "color-fast-240x240" is built by buildColorFast240x240.
// Style names are user-visible (policy, panel aliases), so never change an ID.
