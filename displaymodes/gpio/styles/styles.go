package styles

import (
	"image"

	"github.com/databeast/cyberhud/displaymodes/gpio/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
)

type GpioSnapshot = source.GpioSnapshot

// MaxVisibleRows computes how many rows fit in the panel's vertical space
// given the current TextHints, minus the specified padding rows.
// Returns 0 if RowHeight is non-positive or usable space is non-positive.
// It measures with the baseline face's row height.
func MaxVisibleRows(hints textlayout.TextHints, padding int) int {
	rowHeight := hints.Baseline().RowHeight
	if rowHeight <= 0 {
		return 0
	}
	rows := hints.PixelHeight / rowHeight
	rows -= padding
	if rows < 0 {
		return 0
	}
	return rows
}

// MaxCharsPerRow computes how many monospace glyphs fit in the panel's
// horizontal space given the current TextHints.
// Returns 0 if GlyphAdvance is non-positive or PixelWidth is non-positive.
// It measures with the baseline face's glyph advance.
func MaxCharsPerRow(hints textlayout.TextHints) int {
	advance := hints.Baseline().GlyphAdvance
	if advance <= 0 || hints.PixelWidth <= 0 {
		return 0
	}
	return hints.PixelWidth / advance
}

// buildListInternal renders the GPIO LIVE-FUNCTIONS view — the one idea this
// mode exists to deliver on a headless box's only screen: "what is the header
// actually doing, right now?"
//
// It shows one row per live function (see source.LiveFunctions): standalone
// driven/read pins individually with their level, each bus (SPI0, I2C1, …)
// collapsed to a single "up" row, and unconfigured pins absent entirely. The
// resting state is a calm legible list; because the screen always reflects
// current truth, a line going dark or an output flipping simply shows — the
// human's memory supplies the delta, with no animation.
//
// It renders ENTIRELY on the pixel (sprite) plane: one indicator dot and one
// text label per function, positioned by the SAME row arithmetic so they can
// never desync. ViewData.Text.Rows is left empty so the renderer's TTY text flow is
// never engaged (mixing the two planes desyncs their row positions). Rows
// distribute across the full content height so a tall strip fills top-to-bottom
// instead of clumping, and text is clipped at the panel edge (no ellipsis) so
// nothing runs past a narrow panel.
func buildListInternal(snap GpioSnapshot, ctx style.StyleContext) style.ViewData {
	bridge := ctx.Layout(0)

	if bridge.AvailableContentWidth() == 0 || bridge.AvailableContentHeight() == 0 {
		return style.ViewData{}
	}

	face := textsprite.Face(ctx.Catalog(), "spleen", tiercatalog.TierNormal)

	fns := snap.Functions

	// Idle fallback: nothing on the header is doing anything. A single centered
	// line via the TTY path (no sprites) — honest and does not engage the
	// two-plane machinery.
	if len(fns) == 0 {
		// Sized down to fit rather than truncated, and bound to the tier it was
		// fitted at so the renderer does not re-pick a different font.
		msg := "GPIO idle"
		tier := ctx.FitTierOrSmallest(msg, bridge.AvailableContentWidth(), tiercatalog.TierNormal)
		return style.ViewData{Text: style.TextBlock{Rows: []style.Row{{Text: msg, Font: ctx.Metrics(tier)}}}}
	}

	wOriginX, wOriginY := bridge.ContentOrigin()
	originX, originY := int(wOriginX), int(wOriginY) // world pixels
	availW := bridge.AvailableContentWidth()
	availH := bridge.AvailableContentHeight()

	// Minimum legible row pitch from the font; grow it to fill the panel when
	// there are few rows, so a tall strip distributes rows instead of clumping.
	// A paged list spaces every page as a full one, so rows keep their places
	// when the page turns.
	minPitch := listMinPitch(ctx)
	count := len(fns)
	if snap.Pages > 1 {
		count = listCapacity(ctx)
	}
	rowPitch := availH / count
	if rowPitch < minPitch {
		rowPitch = minPitch
	}

	// The mode pages the list to what fits; drop any row that still would not,
	// so no row is clipped at the bottom.
	maxRows := availH / rowPitch
	if maxRows < 1 {
		maxRows = 1
	}
	if len(fns) > maxRows {
		fns = fns[:maxRows]
	}

	// Dot column on the left; text to its right.
	diameter := led.DiameterForRow(rowPitch)
	if diameter < 4 {
		diameter = 4
	}
	// Text sits right of the dot column, except on slow panels where the dot is
	// suppressed and text reclaims the full width from the left margin.
	isSlow := !ctx.Cap().Fast()
	textGap := diameter + 4
	if isSlow {
		textGap = 0
	}
	textX := originX + textGap
	textWidth := availW - textGap
	// A paged list gives the right edge to its page marker.
	if snap.Pages > 1 {
		textWidth -= pageMarkerWidth
	}
	// Labels are drawn with `face`, so measure with that face's exact metrics.
	var labelMetrics layout.Metrics
	if face != nil {
		fm := face.Metrics()
		labelMetrics = layout.NewMetrics(fm.GlyphAdvance, fm.GlyphWidth, fm.RowHeight, "")
	}

	accent := snap.Accent
	dimmed := snap.Dimmed
	colorOn := snap.Color

	// On slow panels the indicator dots are dropped (SuppressOnSlow): the
	// text row already carries the full "identity + state" so the dot is
	// redundant there. SuppressOnSlow enforces this via the compositor.
	suppCtx := widgets.SuppressionContext{Slow: isSlow, AvailableWidth: availW, AvailableHeight: availH}
	comp := widgets.NewCompositor(suppCtx, widgets.SuppressOnSlow())

	for i, fn := range fns {
		rowY := originY + i*rowPitch

		// A function is "lit" when it is live: a bus is always up, a standalone
		// pin is lit when HIGH. Lit → accent/On, unlit → dimmed/Off.
		fg := dimmed
		state := led.Off
		if fn.Lit() {
			fg = accent
			state = led.On
		}
		// A cycling pin's mark is a rounded square, so it reads as cycling
		// rather than as whichever level the frame caught.
		shape := led.Circle
		if fn.Cycling {
			shape = led.RoundedSquare
		}

		// Indicator dot, vertically centered in the row pitch.
		dotY := rowY + (rowPitch-diameter)/2
		if dotY < rowY {
			dotY = rowY
		}
		comp.Add(led.New(led.Config{
			Shape:      shape,
			State:      state,
			Brightness: -1.0,
			Diameter:   diameter,
			Bounds:     image.Rectangle{Min: image.Pt(originX, dotY)},
			Foreground: fg,
		}))

		// Text label on the SAME row arithmetic. Rows share one font (the dot
		// column is aligned to it), so an over-wide label is clipped exactly at the
		// edge: exact pixel width, whole runes, no ellipsis.
		if face != nil {
			label := fn.Row()
			if labelMetrics.Usable() && textWidth > 0 {
				label = labelMetrics.Clip(label, textWidth)
			}
			labelFG := fg
			if !colorOn {
				labelFG = accent // mono panels ignore color; keep bright text
			}
			comp.Add(textlabel.New(textlabel.Config{
				Text:       label,
				Bounds:     image.Rect(textX, rowY, textX+textWidth, rowY+rowPitch),
				Font:       face,
				Alignment:  textlabel.Left,
				Foreground: labelFG,
			}))
		}
	}

	sprites := comp.Sprites()
	if snap.Pages > 1 {
		sprites = append(sprites, pageMarker(snap, originX+availW-pageMarkerDot, originY, availH)...)
	}
	return style.ViewData{
		Sprites: sprites,
	}
}

// pageMarkerDot is the diameter of one page marker dot, and pageMarkerWidth
// the width the marker takes from the list's text: the dot and a gap.
const (
	pageMarkerDot   = 3
	pageMarkerWidth = pageMarkerDot + 2
)

// pageMarker is the paged list's page indicator: a column of dots at x, one
// per page, centered in the list's height, the shown page filled and the
// others hollow, so it reads on a 1-bit panel. It is drawn on slow panels too,
// where the rows' indicator dots are dropped, since only it says there is more.
func pageMarker(snap GpioSnapshot, x, originY, availH int) []widgets.Sprite {
	pitch := pageMarkerDot + 2
	if snap.Pages*pitch > availH {
		pitch = max(availH/snap.Pages, pageMarkerDot)
	}
	top := originY + (availH-(snap.Pages*pitch-(pitch-pageMarkerDot)))/2
	comp := widgets.NewCompositor(widgets.SuppressionContext{})
	for p := 0; p < snap.Pages; p++ {
		cfg := led.Config{
			State:       led.Off,
			Brightness:  -1.0,
			Diameter:    pageMarkerDot,
			Bounds:      image.Rectangle{Min: image.Pt(x, top+p*pitch)},
			Foreground:  snap.Accent,
			BorderWidth: 1,
			BorderColor: snap.Accent,
		}
		if p == snap.Page {
			cfg.State = led.On
		}
		comp.Add(led.New(cfg))
	}
	return comp.Sprites()
}

// listMinPitch is the least row pitch at which the list's rows stay legible:
// the label font's glyph height and a 2px gap, at least 8px.
func listMinPitch(ctx style.StyleContext) int {
	entry := ctx.Entry(tiercatalog.TierNormal)
	glyphHeight := entry.GlyphHeight
	if glyphHeight <= 0 {
		glyphHeight = entry.RowHeight
	}
	return max(glyphHeight+2, 8)
}

// listCapacity is how many list rows fit the panel in ctx at the least
// legible pitch: the rows of one page.
func listCapacity(ctx style.StyleContext) int {
	h := ctx.Layout(0).AvailableContentHeight()
	return max(h/listMinPitch(ctx), 1)
}
