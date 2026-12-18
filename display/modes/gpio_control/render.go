package gpio_control

import (
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// BuildView constructs the full GPIO Control view result including Colors,
// Sprites, and TextHints-based truncation. It uses registry-based dispatch
// instead of conditional branching on style name strings.
//
// Font resolution is handled by the registry wrapper's tier-based resolution
// (configured as terminus/TierNormal for gpio-control). BuildView no longer
// selects fonts directly — it uses hints.Face for sprite widget faces and
// relies on the registry wrapper for the Items path.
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
