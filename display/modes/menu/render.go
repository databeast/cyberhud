package menu

import (
	"github.com/databeast/cyberhud/display/modes/menu/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView returns the menu mode view data using registry-based style
// dispatch, with the selection on the first entry.
func BuildView(hints textlayout.TextHints, borderBuilder BorderBuilder) style.ViewData {
	return buildView(hints, 0, 0)
}

// buildView renders the menu with the selection at cursor and the list
// scrolled to topRow.
func buildView(hints textlayout.TextHints, cursor, topRow int) style.ViewData {
	p := GetPolicy()

	s, reason := style.ResolveStyle(menuRegistry, hints, "menu", p.Substyle)

	snap := source.BuildData(cursor, topRow)
	ctx := style.NewStyleContext(hints)
	svd := s.Build(snap, p, ctx)
	svd.Cursor = style.CursorAt(snap.Cursor)
	svd.TopRow = snap.TopRow
	svd.StyleReport = style.ReportFor(s, reason, hints)

	return svd
}
