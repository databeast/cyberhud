package menu

import (
	"github.com/databeast/cyberhud/display/modes/menu/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView returns the menu mode view data using registry-based style
// dispatch, with the selection on the first entry. Only tests call it, and
// borderBuilder is ignored (the border frame comes from the style's
// decorations).
func BuildView(hints textlayout.TextHints, borderBuilder BorderBuilder) style.ViewData {
	return buildView(hints, 0, 0)
}

// buildView renders the menu with the selection at cursor and the list
// scrolled to topRow.
func buildView(hints textlayout.TextHints, cursor, topRow int) style.ViewData {
	res := style.ResolveStyle(menuRegistry, hints, "menu", GetPolicy().Substyle)

	snap := source.BuildData(cursor, topRow)
	vd := res.Finish(res.Style.Build(snap, res.Context(hints)))
	vd.Cursor = style.CursorAt(snap.Cursor)
	vd.TopRow = snap.TopRow
	return vd
}
