// Package modekit holds the small pieces of mode logic many display modes
// share: list windowing and the checks on a view's rows. They belong to the
// modes, not to the style contract, so they live here rather than in style.
package modekit

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// AllEmptyItems reports whether items is nil, empty, or only empty strings.
// Styles use it to decide whether to substitute placeholder content.
func AllEmptyItems(items []string) bool {
	for _, item := range items {
		if item != "" {
			return false
		}
	}
	return true
}

// GuardEmptyItems gives a view with no rows one empty row, so the renderer
// has a row to work with. A view that has rows is left unchanged.
func GuardEmptyItems(vd *style.ViewData) {
	if len(vd.Text.Rows) == 0 {
		vd.Text.Rows = []style.Row{{}}
	}
}

// Message is a view of one line of text, centred in the region's default
// face: what a mode shows when it has nothing else to (no data yet, no
// sensors).
func Message(ctx style.StyleContext, text string) style.ViewData {
	return style.ViewData{Text: ctx.LayoutRows(0, []style.RowSpec{{Text: text}})}
}

// WithBanner is the view with text as a new first row, in the region's
// default face, and the block re-solved at its padding. The style's sprites
// move down with its first row, so ones placed beside the rows stay with them.
func WithBanner(ctx style.StyleContext, vd style.ViewData, text string) style.ViewData {
	old := vd.Text
	specs := make([]style.RowSpec, 0, len(old.Rows)+1)
	specs = append(specs, style.RowSpec{Text: text, Font: ctx.DefaultMetrics()})
	for _, r := range old.Rows {
		specs = append(specs, style.RowSpec{Text: r.Text, Font: r.Font, Color: r.Color, Fade: r.Fade})
	}
	vd.Text = ctx.LayoutRows(old.PaddingPct, specs)
	if len(old.Rows) == 0 {
		return vd
	}
	// The old first row's top, and where it now starts below the banner.
	before := int(old.OffsetY)
	after := int(vd.Text.OffsetY) + vd.Text.Rows[0].Height + vd.Text.Spacing
	for i := range old.Rows {
		vd.Text.Rows[i+1].X = old.Rows[i].X // the style's own alignment
	}
	d := image.Pt(0, after-before)
	for i, s := range vd.Sprites {
		vd.Sprites[i] = s.Moved(d)
	}
	return vd
}

// PlacedRows is rows a style placed itself: row i says texts[i], drawn in
// colors[i] at x[i] in tiers[i]'s font, at that font's row height. Any of
// colors, tiers and x may be shorter than texts or nil: a row past its end
// has the default color, no font of its own (the renderer fits one) and
// starts at the left edge.
func PlacedRows(ctx style.StyleContext, texts []string, colors []color.Color, tiers []tiercatalog.Tier, x []style.TTYX) []style.Row {
	rows := make([]style.Row, len(texts))
	for i, t := range texts {
		rows[i].Text = t
		if i < len(colors) {
			rows[i].Color = colors[i]
		}
		if i < len(tiers) && tiers[i] != "" {
			m := ctx.Metrics(tiers[i])
			rows[i].Font, rows[i].Height = m, m.RowHeight()
		}
		if i < len(x) {
			rows[i].X = x[i]
		}
	}
	return rows
}

// BlankText reports whether the view's text block has no row with text.
func BlankText(vd style.ViewData) bool {
	for _, r := range vd.Text.Rows {
		if r.Text != "" {
			return false
		}
	}
	return true
}

// MaxItemLen is the length in bytes of the longest of items, 0 for none.
func MaxItemLen(items []string) int {
	longest := 0
	for _, s := range items {
		longest = max(longest, len(s))
	}
	return longest
}

// ClampList constrains cursor and topRow so the cursor stays within
// [0, itemCount) and within the visible window of maxVisible rows. Used by
// modes with scrollable lists (menu, serial, stemma, gpio, gpio-control).
func ClampList(cursor, topRow, maxVisible, itemCount int) (int, int) {
	if itemCount <= 0 {
		return 0, 0
	}
	cursor = min(max(cursor, 0), itemCount-1)
	if cursor < topRow {
		topRow = cursor
	}
	if maxVisible > 0 && cursor >= topRow+maxVisible {
		topRow = cursor - maxVisible + 1
	}
	return cursor, max(topRow, 0)
}
