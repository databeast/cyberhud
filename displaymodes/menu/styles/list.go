package styles

import (
	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// listCeiling is the largest face the entry list uses: the region's default
// face, so the list shows as many entries as a normal row budget allows.
const listCeiling = tiercatalog.TierNormal

// listBuild is the menu's base look, which every panel runs: the entries as a
// navigable list, every row in the same face. A row's size carries no
// meaning, so no entry is drawn larger than another. The face is the largest,
// up to listCeiling, in which the longest label fits the panel's width whole;
// when none does, the smallest, which clips the longest labels at the edge.
//
// The rows carry no solved positions; the renderer windows them by the
// snapshot's cursor and first visible row, showing Visible of them, with the
// shown block centred vertically. No panel
// declares a text minimum, so tiny panels are not rejected for being too
// small to hold a menu.
func listBuild(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	items := snap.Items
	if len(items) == 0 {
		items = []string{"(no menu items)"}
	}
	bridge := ctx.Layout(0)
	m := listFace(ctx, items, bridge.AvailableContentWidth())
	rows := make([]style.Row, len(items))
	for i, it := range items {
		rows[i] = style.Row{Text: it, Font: m}
	}
	// The eye lands on the middle of the panel, so the shown rows sit there:
	// a list shorter than the panel is centred, and one that fills it keeps
	// only the leftover pixels split above and below.
	visible := max(1, bridge.MaxVisibleRows(m))
	shown := min(visible, len(rows))
	return style.ViewData{Text: style.TextBlock{
		Rows:    rows,
		OffsetY: bridge.CenterY(shown * m.RowHeight()),
		Visible: visible,
	}}
}

// listFace is the face the whole list is drawn in: the largest tier, from
// listCeiling down, in which every item fits widthPx, or the smallest tier
// when none does.
func listFace(ctx style.StyleContext, items []string, widthPx int) layout.Metrics {
	tiers := modekit.TiersDown(ctx, listCeiling)
	if len(tiers) == 0 {
		return ctx.Metrics(listCeiling)
	}
	for _, t := range tiers {
		m := ctx.Metrics(t)
		if allFit(m, items, widthPx) {
			return m
		}
	}
	return ctx.Metrics(tiers[len(tiers)-1])
}

func allFit(m layout.Metrics, items []string, widthPx int) bool {
	for _, it := range items {
		if !m.Fits(it, widthPx) {
			return false
		}
	}
	return true
}
