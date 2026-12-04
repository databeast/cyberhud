package styles

// Placement helpers for the pager core layout.
//
// These answer "where does this go on screen?" for an already-resolved frame.
// Nothing here reads a clock or advances animation state — the PagerSnapshot
// arrives with its lines, scroll offset, and page phase/fade already settled.
//
// The pager shows text and nothing else: no border, no decorative chrome. A
// frame is committed to exactly one plane. Fast (smooth-scroll) frames use the
// renderer's row plane: Items plus a sub-line OffsetY. Typer uses that plane
// without an offset and with left-aligned text. Slow (page-transition)
// frames rasterize the page to a single sprite so the fade can be baked in per pixel,
// which the row plane cannot express. The -smooth sub-style likewise rasterizes
// its scrolling window to a sprite so its top and bottom edges can fade. The two
// planes are never emitted together.

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
)

// pagerPaddingPct is the inset every pager style lays out against: a small, even
// margin that keeps text off the panel edge. It is passed both to ctx.Layout (so
// the style centres against the inset content width) and to ViewData.PaddingPct
// (so the renderer draws into the same content origin).
const pagerPaddingPct = source.PagerPaddingPct

// placeScroll places a smooth-scroll frame on the row plane.
//
// The lines are already the visible window, already truncated to the frame's
// column budget by BuildView. Scrolling text is centered; typer text is
// left-aligned. The resolved offset is passed through to the renderer.
func placeScroll(snap source.PagerSnapshot, _ source.Policy, ctx style.StyleContext, _ def) style.ViewData {
	bridge := ctx.Layout(pagerPaddingPct)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return tooSmallView()
	}

	m := ctx.Metrics(tiercatalog.TierNormal)

	if len(snap.Lines) == 0 {
		return centeredEmptyView(ctx, bridge, false)
	}

	lines := snap.Lines
	offsets := make([]style.TTYX, len(lines))
	tiers := make([]tiercatalog.Tier, len(lines))
	for i, line := range lines {
		if snap.Presentation != source.PresentTyper {
			offsets[i] = bridge.CenterX(runeLen(line), m)
		}
		tiers[i] = tiercatalog.TierNormal
	}

	return style.ViewData{
		Items:       lines,
		Tiers:       tiers,
		LineOffsets: offsets,
		OffsetY:     style.TTYY(snap.OffsetY), // pager scroll offset is TTY-block space
		PaddingPct:  pagerPaddingPct,
		
	}
}

// placeSmooth places a smooth-scroll frame on the sprite plane.
//
// The visible window is rasterized into one content-area image at the frame's
// sub-line offset, lines centred, then its top and bottom bands are faded so
// text dissolves in and out at the edges (dithered on 1-bit panels, blended
// otherwise). The row plane cannot express a per-pixel fade, so this sub-style
// commits the whole frame to the sprite plane.
func placeSmooth(snap source.PagerSnapshot, _ source.Policy, ctx style.StyleContext, _ def) style.ViewData {
	hints := ctx.Hints()
	bridge := ctx.Layout(pagerPaddingPct)
	contentW, contentH := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	if contentW <= 0 || contentH <= 0 {
		return tooSmallView()
	}
	if len(snap.Lines) == 0 {
		return centeredEmptyView(ctx, bridge, false)
	}

	face := resolvePageFace(snap.RowHeight)
	if face == nil {
		return tooSmallView()
	}
	metrics := face.Metrics()
	rowHeight := snap.RowHeight
	if rowHeight <= 0 {
		rowHeight = metrics.RowHeight
	}
	if rowHeight <= 0 {
		return tooSmallView()
	}
	yOffset := 0
	if rowHeight > metrics.GlyphHeight {
		yOffset = (rowHeight - metrics.GlyphHeight) / 2
	}

	fg := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	img := image.NewRGBA(image.Rect(0, 0, contentW, contentH))
	for row, line := range snap.Lines {
		y := row*rowHeight + snap.OffsetY + yOffset
		if y >= contentH {
			break
		}
		x := (contentW - runeLen(line)*metrics.GlyphAdvance) / 2
		if x < 0 {
			x = 0
		}
		font.DrawText(img, face, line, x, y, fg, contentW)
	}

	origin := bridge.CellToPixel(0, 0, layout.NewMetrics(metrics.GlyphAdvance, metrics.GlyphWidth, rowHeight, ""))
	band := rowHeight
	if band > contentH/4 {
		band = contentH / 4
	}
	texteffect.ApplyEdges(img, origin, band, band, style.Capability(hints.Capability).FadeStyle())

	return style.ViewData{
		PaddingPct: pagerPaddingPct,
		Sprites: []widgets.Sprite{{
			Image:    img,
			Position: origin,
			Label:    "pager-smooth",
		}},
	}
}

// placePage places a page-transition frame on the sprite plane.
//
// The page text is rasterized to one image with the frame's fade baked in, so the
// whole page fades as one piece. Output is static: a settled page holds until the
// next transition, and mid-fade frames are driven by BuildView advancing Fade,
// not by the renderer.
func placePage(snap source.PagerSnapshot, _ source.Policy, ctx style.StyleContext, _ def) style.ViewData {
	hints := ctx.Hints()
	bridge := ctx.Layout(pagerPaddingPct)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return tooSmallView()
	}

	page := renderPageImage(snap, bridge, hints)
	if page == nil {
		return centeredEmptyView(ctx, bridge, true)
	}

	return style.ViewData{
		
		PaddingPct: pagerPaddingPct,
		Sprites: []widgets.Sprite{{
			Image:    page,
			Position: image.Point{},
			Label:    "pager-page",
		}},
	}
}

// renderPageImage rasterizes the resolved page lines into a panel-sized image
// with the frame's fade applied per pixel (a dither dissolve on 1-bit panels, a
// smooth blend otherwise). Returns nil when there is nothing to draw.
func renderPageImage(snap source.PagerSnapshot, bridge layout.LayoutCalculator, hints textlayout.TextHints) *image.RGBA {
	if len(snap.Lines) == 0 {
		return nil
	}

	w := hints.PixelWidth
	h := hints.PixelHeight
	if w <= 0 || h <= 0 {
		return nil
	}

	face := resolvePageFace(snap.RowHeight)
	if face == nil {
		return nil
	}
	metrics := face.Metrics()
	rowHeight := snap.RowHeight
	if rowHeight <= 0 {
		rowHeight = metrics.RowHeight
	}
	if rowHeight <= 0 {
		return nil
	}

	fg := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	rowMetrics := layout.NewMetrics(metrics.GlyphAdvance, metrics.GlyphWidth, rowHeight, "")
	contentW := bridge.AvailableContentWidth()
	contentH := bridge.AvailableContentHeight()
	maxRows := contentH / rowHeight
	if maxRows <= 0 {
		maxRows = 1
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for row := 0; row < len(snap.Lines) && row < maxRows; row++ {
		origin := bridge.CellToPixel(row, 0, rowMetrics)
		yOffset := 0
		if rowHeight > metrics.GlyphHeight {
			yOffset = (rowHeight - metrics.GlyphHeight) / 2
		}
		font.DrawText(img, face, snap.Lines[row], origin.X, origin.Y+yOffset, fg, origin.X+contentW)
	}
	texteffect.Apply(img, image.Point{}, snap.Fade, style.Capability(hints.Capability).FadeStyle())
	return img
}

// centeredEmptyView places a single "(no content)" message, centred. Used by
// both planes when the frame carries no lines.
func centeredEmptyView(ctx style.StyleContext, bridge layout.LayoutCalculator, static bool) style.ViewData {
	const msg = "(no content)"
	// Size the message down until it fits whole rather than truncating it, and
	// emit the tier it was measured at so the renderer draws the same font.
	tier := ctx.FitTierOrSmallest(msg, bridge.AvailableContentWidth(), tiercatalog.TierNormal)
	m := ctx.Metrics(tier)

	text := msg
	offsetX := bridge.CenterX(runeLen(text), m)
	blockH := m.RowHeight()
	offsetY := style.TTYY((bridge.AvailableContentHeight() - blockH) / 2)
	if offsetY < 0 {
		offsetY = 0
	}

	return style.ViewData{
		Items:       []string{text},
		Tiers:       []tiercatalog.Tier{tier},
		LineOffsets: []style.TTYX{offsetX},
		OffsetY:     offsetY,
		PaddingPct:  pagerPaddingPct,
	}
}

// tooSmallView is the degenerate placement for a panel with no usable content
// area.
func tooSmallView() style.ViewData {
	return style.ViewData{Items: []string{"(too small)"}, PaddingPct: pagerPaddingPct}
}

// resolvePageFace picks the font face for the page sprite, matching the row
// height the frame was resolved against.
func resolvePageFace(rowHeight int) font.Face {
	if rowHeight <= 0 {
		return font.Default()
	}
	return font.ByHeight(rowHeight)
}

// runeLen counts runes so centering is correct for multi-byte content.
func runeLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
