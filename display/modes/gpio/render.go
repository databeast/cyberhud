package gpio

import (
	"github.com/databeast/cyberhud/display/modes/gpio/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// BuildView constructs a full style.ViewData for the GPIO mode, using the current policy
// and the provided TextHints for adaptive layout.
// The warnings parameter carries hardware pin notices; with no pins, the first
// warning is shown in place of "GPIO unavailable".
//
// Dispatch flow: style.ResolveStyle picks the style that fits the region
// (panel alias, then fitness) → Build(snapshot, ctx). source.SnapshotOf
// resolves the policy's colors into the snapshot, so styles never read it.
//
// Framework pattern demonstrated: Registry-based dispatch with accent color integration.
func BuildView(pins []gpiomgr.PinState, hints textlayout.TextHints, warnings []string) style.ViewData {
	if len(pins) == 0 {
		msg := "GPIO unavailable"
		if len(warnings) > 0 && warnings[0] != "" {
			msg = warnings[0]
		}
		return modekit.Message(style.NewStyleContext(hints, style.NoDecor()), msg)
	}

	// Registry-based dispatch: alias → fitness. The mode has one view, so there
	// is no sub-style to choose.
	res := style.ResolveStyle(gpioRegistry, hints, "gpio", "")
	return res.Finish(res.Style.Build(source.SnapshotOf(pins, GetPolicy()), res.Context(hints)))
}
