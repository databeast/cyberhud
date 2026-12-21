package styles

import (
	"github.com/databeast/cyberhud/display/modes/menu/source"
	"github.com/databeast/cyberhud/display/style"
)

var PlainStyle = def{
	id:   style.ID{Named: "plain", Cap: style.MonoSlow},
	need: style.TextNeed{Rows: 2, Chars: 6},
	p:    Params{BuildFn: plainBuild},
}

func plainBuild(snapshot source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	return style.ViewData{Text: listBlock(snapshot.Items, 0)}
}

// listBlock is the menu's entries as a navigable list: rows with no solved
// geometry, which the renderer windows by Cursor and TopRow.
func listBlock(items []string, paddingPct int) style.TextBlock {
	if len(items) == 0 {
		items = []string{"(no menu items)"}
	}
	rows := make([]style.Row, len(items))
	for i, it := range items {
		rows[i] = style.Row{Text: it}
	}
	return style.TextBlock{Rows: rows, PaddingPct: paddingPct}
}
