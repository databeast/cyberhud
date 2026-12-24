package menu

import (
	displaymodes "github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// buildView renders the menu using registry-based style dispatch, with the
// selection at cursor, the list scrolled to topRow and note shown, and
// returns the entries it drew. entriesFor gives the entries for the resolved
// style's sub-style, so the list a frame draws always matches its style.
func buildView(hints textlayout.TextHints, entriesFor func(substyle string) []source.Entry, cursor, topRow int, note source.Note) (style.ViewData, []source.Entry) {
	res := style.ResolveStyle(menuRegistry, hints, displaymodes.Menu, policy.Get().Substyle)
	entries := entriesFor(res.Style.ID().Substyle())
	snap := source.BuildData(entries, cursor, topRow, note)
	vd := res.Finish(res.Style.Build(snap, res.Context(hints)))
	vd.Cursor = style.CursorAt(snap.Cursor)
	vd.TopRow = snap.TopRow
	return vd, entries
}
