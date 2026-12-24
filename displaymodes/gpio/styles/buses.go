package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
)

// buildTextRows places a text view's rows (the bus view's or the panel
// view's, already paged by the mode): each header row at the left margin in
// the accent, and the rows under it indented by one glyph, in the accent when
// they are live and dimmed when not. Each row draws the most detailed of its
// texts that fits the width, so a narrow panel loses detail before anything
// is clipped. Rows share the list's pitch arithmetic, and a paged view has
// the list's page marker. With no rows, empty is shown instead.
func buildTextRows(snap GpioSnapshot, ctx style.StyleContext, empty string) style.ViewData {
	bridge := ctx.Layout(0)
	availW, availH := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	if availW == 0 || availH == 0 {
		return style.ViewData{}
	}
	if len(snap.Rows) == 0 {
		msg := empty
		tier := ctx.FitTierOrSmallest(msg, availW, tiercatalog.TierNormal)
		return style.ViewData{Text: style.TextBlock{Rows: []style.Row{{Text: msg, Font: ctx.Metrics(tier)}}}}
	}

	face := textsprite.Face(ctx.Catalog(), "spleen", tiercatalog.TierNormal)
	if face == nil {
		return style.ViewData{}
	}
	fm := face.Metrics()
	metrics := layout.NewMetrics(fm.GlyphAdvance, fm.GlyphWidth, fm.RowHeight, "")

	wOriginX, wOriginY := bridge.ContentOrigin()
	originX, originY := int(wOriginX), int(wOriginY)

	count := len(snap.Rows)
	if snap.Pages > 1 {
		count = listCapacity(ctx)
	}
	rowPitch := max(availH/count, listMinPitch(ctx))
	rows := snap.Rows[:min(len(snap.Rows), max(availH/rowPitch, 1))]

	textWidth := availW
	if snap.Pages > 1 {
		textWidth -= pageMarkerWidth
	}
	indent := fm.GlyphAdvance

	comp := widgets.NewCompositor(widgets.SuppressionContext{AvailableWidth: availW, AvailableHeight: availH})
	for i, r := range rows {
		x, w := originX, textWidth
		if r.Child {
			x, w = x+indent, w-indent
		}
		fg := snap.Dimmed
		if r.Lit || !snap.Color {
			fg = snap.Accent
		}
		rowY := originY + i*rowPitch
		comp.Add(textlabel.New(textlabel.Config{
			Text:       fitCandidate(r.Candidates, metrics, w),
			Bounds:     image.Rect(x, rowY, x+w, rowY+rowPitch),
			Font:       face,
			Alignment:  textlabel.Left,
			Foreground: fg,
		}))
	}

	sprites := comp.Sprites()
	if snap.Pages > 1 {
		sprites = append(sprites, pageMarker(snap, originX+availW-pageMarkerDot, originY, availH)...)
	}
	return style.ViewData{Sprites: sprites}
}

// fitCandidate is the first of candidates, most detailed first, that fits w
// pixels in metrics; when none does, the last, clipped to w.
func fitCandidate(candidates []string, metrics layout.Metrics, w int) string {
	if len(candidates) == 0 {
		return ""
	}
	for _, c := range candidates {
		if metrics.Fits(c, w) {
			return c
		}
	}
	return metrics.Clip(candidates[len(candidates)-1], w)
}
