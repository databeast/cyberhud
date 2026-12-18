package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// textBlock is the single font decision for a block of text rows. Every row is
// emitted with tier, and every measurement and every sprite placed beside a
// row uses m, so the renderer draws exactly the font the style laid out with.
//
// Without this, a style that emits bare rows (no Tiers) and measures with
// ctx.DefaultMetrics() is re-fonted by the renderer to the largest face that
// fits the width: the rows grow, overflow the panel, and land under sprites
// that were placed for the smaller face.
type textBlock struct {
	bridge  layout.LayoutCalculator
	tier    tiercatalog.Tier
	m       layout.Metrics
	rows    int         // how many of the requested rows fit
	offsetY layout.TTYY // block offset in the TTY frame
}

// blockPlacement says where a text block sits vertically.
type blockPlacement int

const (
	blockCentered blockPlacement = iota // centered in the content height
	blockTop                            // at the top of the content area
)

// fitTextBlock picks the largest tier, no larger than ceiling, at which every
// row in texts fits the content width (less reservePx, the room a row keeps
// for an inline sprite) and all rows fit the content height. When no tier
// fits them all, it uses the smallest tier and keeps as many leading rows as
// fit; callers order rows most important first.
//
// Blank rows are slots for sprites (a sparkline, say): they take height but
// are not measured for width.
func fitTextBlock(ctx style.StyleContext, bridge layout.LayoutCalculator, texts []string, reservePx int, ceiling tiercatalog.Tier, place blockPlacement) textBlock {
	width := bridge.AvailableContentWidth()
	height := bridge.AvailableContentHeight()

	tiers := ctx.FontCatalog().Tiers() // ascending
	chosen := tiercatalog.Tier("")
	for i := len(tiers) - 1; i >= 0; i-- {
		t := tiers[i]
		if tierAbove(tiers, t, ceiling) {
			continue
		}
		m := ctx.Metrics(t)
		if !m.Usable() || len(texts)*m.RowHeight() > height {
			continue
		}
		if rowsFit(m, texts, width, reservePx) {
			chosen = t
			break
		}
	}
	if chosen == "" {
		if len(tiers) > 0 {
			chosen = tiers[0]
		} else {
			chosen = tiercatalog.TierNormal
		}
	}

	b := textBlock{bridge: bridge, tier: chosen, m: ctx.Metrics(chosen), rows: len(texts)}
	if rh := b.m.RowHeight(); rh > 0 && b.rows*rh > height {
		b.rows = height / rh
		if b.rows < 1 {
			b.rows = 1
		}
	}
	if place == blockCentered {
		b.offsetY = bridge.CenterBlockY(uniformRowHeights(b.rows, b.m.RowHeight()), 0)
	}
	return b
}

// tierAbove reports whether t sits above ceiling in the catalog's ascending order.
func tierAbove(tiers []tiercatalog.Tier, t, ceiling tiercatalog.Tier) bool {
	ti, ci := -1, -1
	for i, x := range tiers {
		if x == t {
			ti = i
		}
		if x == ceiling {
			ci = i
		}
	}
	return ci >= 0 && ti > ci
}

func rowsFit(m layout.Metrics, texts []string, width, reservePx int) bool {
	for _, s := range texts {
		if s == "" {
			continue
		}
		if !m.Fits(s, width-reservePx) {
			return false
		}
	}
	return true
}

// lines is a block's text rows before layout: each row's text and color.
type lines struct {
	text   []string
	colors []color.Color
}

// add appends a row.
func (l *lines) add(text string, c color.Color) {
	l.text = append(l.text, text)
	l.colors = append(l.colors, c)
}

// emit writes l into vd as the view's text block: rows beyond what fits are
// dropped, and every row is drawn in the block's font at its row height,
// starting at the content's left edge. It returns how many rows are shown.
func (b textBlock) emit(vd *style.ViewData, l lines) int {
	n := min(len(l.text), b.rows)
	rows := make([]style.Row, n)
	for i := range rows {
		rows[i] = style.Row{Text: l.text[i], Font: b.m, Height: b.m.RowHeight(), Color: l.colors[i]}
	}
	vd.Text = style.TextBlock{Rows: rows, OffsetY: b.offsetY, Visible: n, PaddingPct: thermalPaddingPct}
	return n
}

// thermalPaddingPct is the inset every thermal layout is solved with.
const thermalPaddingPct = 5

// rowTop returns the world y of row i's top edge: the renderer places the
// block at OffsetY below the content origin.
func (b textBlock) rowTop(i int) int {
	return b.bridge.TTYToPixel(0, b.offsetY).Y + i*b.m.RowHeight()
}

// rowHeight is the block's row pitch in pixels.
func (b textBlock) rowHeight() int { return b.m.RowHeight() }

// blockBottom returns the world y just below the last row that fits.
func (b textBlock) blockBottom() int { return b.rowTop(b.rows) }

// inlineX returns the world x where an inline sprite starts on rows whose
// longest text is longest: one space after the text.
func (b textBlock) inlineX(longest string) int {
	wOx, _ := b.bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	return ox + b.m.TextWidth(longest) + b.m.Advance()
}

// centerX returns the line offset that centers text in the content width.
func (b textBlock) centerX(text string) layout.TTYX {
	return b.bridge.CenterX(len(text), b.m)
}

// longestText returns the widest of texts in the block's font.
func (b textBlock) longestText(texts []string) string {
	best, bestW := "", -1
	for _, s := range texts {
		if w := b.m.TextWidth(s); w > bestW {
			best, bestW = s, w
		}
	}
	return best
}

// rowRect returns the world rectangle of rows [first, first+n) from x0 to x1,
// inset by 1px top and bottom so adjacent sprites do not touch.
func (b textBlock) rowRect(first, n, x0, x1 int) image.Rectangle {
	top := b.rowTop(first) + 1
	bottom := b.rowTop(first+n) - 1
	if bottom <= top {
		bottom = top + 1
	}
	return image.Rect(x0, top, x1, bottom)
}
