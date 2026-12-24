package styles

import (
	"image"
	"image/color"
	"strconv"

	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/borderframe"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// Row colors. A 1-bit panel draws every row white: its mark and text carry
// the state.
var (
	colorLit   = sharedcolor.GPIOPalette.Active     // HIGH, cycling, a bus up
	colorQuiet = color.RGBA{0xAA, 0xAA, 0xAA, 0xFF} // LOW, an input, idle
	colorHeld  = color.RGBA{0x70, 0x70, 0x70, 0xFF} // controlled by something else
	colorMono  = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
)

// rowColor is row r's text and mark color on the panel in ctx.
func rowColor(r source.Row, ctx style.StyleContext) color.RGBA {
	switch {
	case ctx.Cap().Mono():
		return colorMono
	case !r.Settable && !r.Bus:
		return colorHeld
	case r.Lit:
		return colorLit
	default:
		return colorQuiet
	}
}

// listMinPitch is the least row pitch at which rows stay legible: the label
// font's glyph height and a 2px gap, at least 8px.
func listMinPitch(ctx style.StyleContext) int {
	entry := ctx.Entry(tiercatalog.TierNormal)
	glyph := entry.GlyphHeight
	if glyph <= 0 {
		glyph = entry.RowHeight
	}
	return max(glyph+2, 8)
}

// listCapacity is how many rows fit the panel in ctx: the rows of one page.
func listCapacity(ctx style.StyleContext) int {
	return max(ctx.Layout(0).AvailableContentHeight()/listMinPitch(ctx), 1)
}

// pageMarkerDot is a page marker dot's diameter, and pageMarkerWidth the
// width the marker takes from the rows: the dot and a gap.
const (
	pageMarkerDot   = 3
	pageMarkerWidth = pageMarkerDot + 2
)

// rowsBuild places the control rows (already paged by the mode): a cursor
// column, then on each row its mark (unless marks is false) and its text.
// The cursor row has a ">" in the cursor column. Marks say what a pin is set
// to by shape, so they read on a 1-bit panel: an output a filled dot, lit at
// HIGH; an input a ring; an idle pin a small dot; a cycling pin a rounded
// square; a bus a filled square. A paged view has a page marker at the right
// edge. Rows spread over the panel's height, as a full page when paged, so
// they keep their places when the page turns.
func rowsBuild(data source.Data, ctx style.StyleContext, marks bool) style.ViewData {
	bridge := ctx.Layout(0)
	availW, availH := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	if availW == 0 || availH == 0 {
		return style.ViewData{}
	}
	if len(data.Rows) == 0 {
		msg := "no pins"
		tier := ctx.FitTierOrSmallest(msg, availW, tiercatalog.TierNormal)
		return style.ViewData{Text: style.TextBlock{Rows: []style.Row{{Text: msg, Font: ctx.Metrics(tier)}}}}
	}
	face := textsprite.Face(ctx.Catalog(), "spleen", tiercatalog.TierNormal)
	if face == nil {
		return style.ViewData{}
	}
	fm := face.Metrics()
	metrics := layout.NewMetrics(fm.GlyphAdvance, fm.GlyphWidth, fm.RowHeight, "")

	wx, wy := bridge.ContentOrigin()
	originX, originY := int(wx), int(wy)

	count := len(data.Rows)
	if data.Pages > 1 {
		count = listCapacity(ctx)
	}
	pitch := max(availH/count, listMinPitch(ctx))
	rows := data.Rows[:min(len(data.Rows), max(availH/pitch, 1))]

	cursorW := fm.GlyphAdvance + 1
	diameter := 0
	if marks {
		diameter = max(led.DiameterForRow(pitch), 4)
	}
	textX := originX + cursorW
	if marks {
		textX += diameter + 3
	}
	textRight := originX + availW
	if data.Pages > 1 {
		textRight -= pageMarkerWidth
	}

	comp := widgets.NewCompositor(widgets.SuppressionContext{AvailableWidth: availW, AvailableHeight: availH})
	for i, r := range rows {
		y := originY + i*pitch
		fg := rowColor(r, ctx)
		if i == data.Cursor {
			comp.Add(textlabel.New(textlabel.Config{
				Text: ">", Bounds: image.Rect(originX, y, originX+cursorW, y+pitch),
				Font: face, Alignment: textlabel.Left, Foreground: fg,
			}))
		}
		if marks {
			comp.Add(led.New(markConfig(r, fg, diameter, image.Pt(originX+cursorW, y+(pitch-diameter)/2))))
		}
		comp.Add(textlabel.New(textlabel.Config{
			Text:       metrics.Clip(r.Text, textRight-textX),
			Bounds:     image.Rect(textX, y, textRight, y+pitch),
			Font:       face,
			Alignment:  textlabel.Left,
			Foreground: fg,
		}))
	}
	sprites := comp.Sprites()
	if data.Pages > 1 {
		sprites = append(sprites, pageMarker(data, ctx, originX+availW-pageMarkerDot, originY, availH)...)
	}
	return style.ViewData{Sprites: sprites}
}

// markConfig is row r's mark: its shape says what the pin is set to.
func markConfig(r source.Row, fg color.RGBA, diameter int, at image.Point) led.Config {
	cfg := led.Config{
		Shape:      led.Circle,
		State:      led.Off,
		Brightness: -1.0,
		Diameter:   diameter,
		Bounds:     image.Rectangle{Min: at},
		Foreground: fg,
	}
	switch {
	case r.Bus:
		cfg.Shape, cfg.State = led.Square, led.On
	case r.Cycling:
		cfg.Shape, cfg.State = led.RoundedSquare, led.On
	case r.Function == gpiomgr.FuncOutHigh:
		cfg.State = led.On
	case r.Function == gpiomgr.FuncOutLow:
		cfg.BorderWidth, cfg.BorderColor = 1, fg
		cfg.State = led.On
		cfg.Foreground = sharedcolor.Dim(fg)
	case r.Function == gpiomgr.FuncIdle:
		small := max(diameter/2, 3)
		cfg.Diameter = small
		cfg.Bounds.Min = at.Add(image.Pt((diameter-small)/2, (diameter-small)/2))
	default: // an input: a ring
		cfg.BorderWidth, cfg.BorderColor = 1, fg
	}
	return cfg
}

// pageMarker is a paged view's page indicator: a column of dots at x, one per
// page, centered in the rows' height, the shown page filled and the others
// hollow.
func pageMarker(data source.Data, ctx style.StyleContext, x, originY, availH int) []widgets.Sprite {
	fg := colorQuiet
	if ctx.Cap().Mono() {
		fg = colorMono
	}
	pitch := pageMarkerDot + 2
	if data.Pages*pitch > availH {
		pitch = max(availH/data.Pages, pageMarkerDot)
	}
	top := originY + (availH-(data.Pages*pitch-(pitch-pageMarkerDot)))/2
	comp := widgets.NewCompositor(widgets.SuppressionContext{})
	for p := 0; p < data.Pages; p++ {
		cfg := led.Config{
			State:       led.Off,
			Brightness:  -1.0,
			Diameter:    pageMarkerDot,
			Bounds:      image.Rectangle{Min: image.Pt(x, top+p*pitch)},
			Foreground:  fg,
			BorderWidth: 1,
			BorderColor: fg,
		}
		if p == data.Page {
			cfg.State = led.On
		}
		comp.Add(led.New(cfg))
	}
	return comp.Sprites()
}

// gridBuild places the rows as a grid of marks, one cell per row, each with
// the pin's number under its mark, and a frame round the cursor's cell. It is
// not paged: the mode passes every row, and the grid scrolls to keep the
// cursor in view.
func gridBuild(data source.Data, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	if len(data.Rows) == 0 || hints.PixelWidth == 0 || hints.PixelHeight == 0 {
		return rowsBuild(data, ctx, true)
	}
	face := textsprite.Face(ctx.Catalog(), "spleen", tiercatalog.TierSmall)
	diameter := max(hints.Baseline().GlyphHeight, 6)
	labelH := 0
	if face != nil {
		labelH = face.Metrics().RowHeight
	}
	cell := max(2*diameter, diameter+labelH+4)
	cols := max(hints.PixelWidth/cell, 1)
	visibleRows := max(hints.PixelHeight/cell, 1)
	visible := cols * visibleRows

	start := 0
	if data.Cursor >= visible {
		start = (data.Cursor/cols - visibleRows + 1) * cols
	}
	end := min(start+visible, len(data.Rows))

	comp := widgets.NewCompositor(widgets.SuppressionContext{AvailableWidth: hints.PixelWidth, AvailableHeight: hints.PixelHeight})
	for i := start; i < end; i++ {
		r := data.Rows[i]
		local := i - start
		x, y := (local%cols)*cell, (local/cols)*cell
		fg := rowColor(r, ctx)
		comp.Add(led.New(markConfig(r, fg, diameter, image.Pt(x+(cell-diameter)/2, y+2))))
		if face != nil {
			label := r.Text
			if !r.Bus {
				label = strconv.Itoa(r.Pin)
			}
			comp.Add(textlabel.New(textlabel.Config{
				Text: label, Bounds: image.Rect(x, y+diameter+3, x+cell, y+cell),
				Font: face, Alignment: textlabel.Center, Foreground: fg,
			}))
		}
		if i == data.Cursor {
			comp.Add(borderframe.New(borderframe.Config{Bounds: image.Rect(x, y, x+cell, y+cell)}))
		}
	}
	return style.ViewData{Sprites: comp.Sprites()}
}
