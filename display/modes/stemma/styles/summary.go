package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
)

// summaryBuild is the compact engine: one line counting the devices that
// answered, centered at the largest font that fits, or the no-devices notice
// when nothing is known.
func summaryBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	if len(snap.Rows) == 0 {
		return noDevices(ctx, p)
	}
	return centeredLine(ctx, snap.Summary(), p.ceiling())
}
