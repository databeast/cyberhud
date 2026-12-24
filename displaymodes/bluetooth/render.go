package bluetooth

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// buildView renders snap with the style that best fits the panel.
func buildView(hints textlayout.TextHints, snap source.Snapshot) style.ViewData {
	res := style.ResolveStyle(bluetoothRegistry, hints, modeID, "")
	vd := res.Finish(res.Style.Build(snap, res.Context(hints)))
	vd.Cursor = style.CursorAt(snap.Cursor)
	vd.TopRow = snap.TopRow
	return vd
}
