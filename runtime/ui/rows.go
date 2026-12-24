package ui

import (
	"image/color"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/ansitext"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// rowView is a view's text block written out as the per-row data the draw
// path reads: each row's text, colour, fade, font and horizontal offset, the
// block geometry the style solved, and the list's navigation state.
type rowView struct {
	Items       []string
	Colors      []color.Color
	Fades       []texteffect.Fade
	Spans       [][]ansitext.Segment
	FontIDs     []string
	LineOffsets []layout.TTYX
	RowHeights  []int

	OffsetY      layout.TTYY
	Spacing      int
	VisibleCount int
	PaddingPct   int

	Cursor style.Cursor
	TopRow int
}

// rowsOf writes out v's Text block. A navigable list's block carries no
// solved geometry (no row heights): it is windowed by Cursor and TopRow, so
// no offsets or heights are written out for it. A row with no Font gets no
// font ID, leaving it to the renderer's auto-fit when no row names one.
func rowsOf(v style.ViewData) rowView {
	rows := v.Text.Rows
	rv := rowView{
		OffsetY:      v.Text.OffsetY,
		Spacing:      v.Text.Spacing,
		VisibleCount: v.Text.Visible,
		PaddingPct:   v.Text.PaddingPct,
		Cursor:       v.Cursor,
		TopRow:       v.TopRow,
	}
	n := len(rows)
	if n == 0 {
		return rv
	}
	rv.Items = make([]string, n)
	solved := false
	for _, r := range rows {
		if r.Height > 0 {
			solved = true
			break
		}
	}
	if solved {
		rv.LineOffsets = make([]layout.TTYX, n)
		rv.RowHeights = make([]int, n)
	}
	for i, r := range rows {
		rv.Items[i] = r.Text
		if solved {
			rv.LineOffsets[i] = r.X
			rv.RowHeights[i] = r.Height
		}
		if r.Color != nil {
			if rv.Colors == nil {
				rv.Colors = make([]color.Color, n)
			}
			rv.Colors[i] = r.Color
		}
		if len(r.Spans) > 0 {
			if rv.Spans == nil {
				rv.Spans = make([][]ansitext.Segment, n)
			}
			rv.Spans[i] = r.Spans
		}
		if r.Fade != texteffect.Visible {
			if rv.Fades == nil {
				rv.Fades = make([]texteffect.Fade, n)
			}
			rv.Fades[i] = r.Fade
		}
		if id := r.Font.FontID(); id != "" {
			if rv.FontIDs == nil {
				rv.FontIDs = make([]string, n)
			}
			rv.FontIDs[i] = string(id)
		}
	}
	return rv
}
