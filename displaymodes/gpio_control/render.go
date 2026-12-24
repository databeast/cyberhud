package gpio_control

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// pageRower is a style whose rows page: it says how many a page holds on a
// panel, 0 when it shows them all.
type pageRower interface {
	PageRows(ctx style.StyleContext) int
}

// BuildView resolves the style for the panel and builds it from the pins,
// with the cursor on pin cursorPin (or, when that row cannot be set, the
// first that can). The page shown is the one holding the cursor.
func BuildView(pins []gpiomgr.PinState, hints textlayout.TextHints, cursorPin int) style.ViewData {
	res, ctx := resolve(hints)
	data := source.Paged(source.Rows(pins), cursorPin, perPage(res, ctx))
	return res.Finish(res.Style.Build(data, ctx))
}

// resolve is the style that draws a region with hints, and its context.
func resolve(hints textlayout.TextHints) (style.Resolved[source.Data], style.StyleContext) {
	res := style.ResolveStyle(gpioControlRegistry, hints, "gpio-control", PolicySnapshot().Substyle)
	return res, res.Context(hints)
}

// perPage is how many rows a page of the resolved style holds, 0 for one
// that shows them all.
func perPage(res style.Resolved[source.Data], ctx style.StyleContext) int {
	if r, ok := res.Style.(pageRower); ok {
		return r.PageRows(ctx)
	}
	return 0
}

// pageRowsFor is how many rows a page holds on a region with hints, as
// BuildView pages them.
func pageRowsFor(hints textlayout.TextHints) int {
	res, ctx := resolve(hints)
	return perPage(res, ctx)
}
