package gpio_control

import (
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// BuildView resolves the style for the panel and builds it from the pins and
// the cursor row (0 when omitted). It selects no fonts itself; the styles
// resolve them from the tier catalog.
func BuildView(pins []gpiomgr.PinState, hints textlayout.TextHints, cursor ...int) style.ViewData {
	pol := PolicySnapshot()

	// Build snapshot for registry-based dispatch.
	cur := 0
	if len(cursor) > 0 {
		cur = cursor[0]
	}
	snap := source.Data{
		Pins:   pins,
		Cursor: cur,
		TopRow: 0,
	}

	// Registry-based dispatch: configured → alias → fitness.
	res := style.ResolveStyle(gpioControlRegistry, hints, "gpio-control", pol.Substyle)
	return res.Finish(res.Style.Build(snap, res.Context(hints)))
}
