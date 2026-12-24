package styles

// Summary layout: the dashboard's "is this box okay, and which part isn't"
// view. A centered block of rows (hostname, health verdict, uptime, and the
// address with the web UI note appended) with a row of labeled indicator LEDs between the verdict and
// the facts, one LED per health channel the host measures.
//
// The LED row reserves two blank text rows in the block, one for the LEDs and
// one for their labels, and draws sprites into those bands. The row solver
// therefore owns the vertical fit: on a short panel the rows at the end of the
// block, web line first, are dropped by FitRows, and the LEDs are drawn only
// when their bands remain.

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/displaymodes/dashboard/source"
)

// hostnameFontFamily is the bold face family the hostname title is drawn in.
// It is a named family: no size-based lookup picks it, so it never shows up in
// another mode's text.
const hostnameFontFamily = "terminusb"

const (
	// summaryLEDBandRow and summaryLabelBandRow are the indexes of the blank
	// rows the LEDs and their labels are drawn into, when the block has them.
	summaryLEDBandRow   = 2
	summaryLabelBandRow = 3

	// ledColumnChars is the width of one LED column in label characters: the
	// 3-letter label plus a gutter either side.
	ledColumnChars = 5
)

// buildSummary lays out the summary view for color panels.
func buildSummary(data source.View, ctx style.StyleContext, _ styleDef) style.ViewData {
	bridge := ctx.Layout(0)
	cw := bridge.AvailableContentWidth()

	white := color.RGBA{255, 255, 255, 255}
	dimmed := color.RGBA{180, 180, 180, 255}

	// fit sizes a row down from its preferred tier until its whole text fits
	// the width; a row is never clipped while a smaller tier would hold it.
	fit := func(text string, want tiercatalog.Tier) layout.Metrics {
		tier, ok := ctx.FitTier(text, cw, want)
		if !ok {
			if all := ctx.FontCatalog().Tiers(); len(all) > 0 {
				tier = all[0] // ascending: smallest first
			}
		}
		return ctx.Metrics(tier)
	}

	// The hostname is the panel's title: the largest bold face that holds it in
	// a band a quarter of the content height. Its row is blank and the name is
	// drawn into the band as a label. A name too long for even the smallest
	// bold face falls back to an ordinary text row.
	hostRow := style.RowSpec{Text: data.Hostname, Font: fit(data.Hostname, tiercatalog.TierLarge), Color: data.Accent}
	hostFace := textsprite.Fit(ctx.Catalog(), hostnameFontFamily, data.Hostname, image.Pt(cw, bridge.AvailableContentHeight()/4))
	if hostFace != nil {
		m := hostFace.Metrics()
		hostRow = style.RowSpec{Font: layout.NewMetrics(m.GlyphAdvance, m.GlyphWidth, m.RowHeight, font.ID(hostFace.ID()))}
	}

	health := healthSummary(data.Health)
	specs := []style.RowSpec{
		hostRow,
		{Text: health, Font: fit(health, tiercatalog.TierLarge), Color: severityColor(data.Health.Overall, healthOKColor)},
	}
	if len(data.LEDs) > 0 {
		// Blank rows holding the LED sprites and their labels.
		specs = append(specs,
			style.RowSpec{Font: ctx.Metrics(tiercatalog.TierLarge)},
			style.RowSpec{Font: ctx.Metrics(tiercatalog.TierSmall)},
		)
	}
	specs = append(specs,
		style.RowSpec{Text: data.Uptime, Font: fit(data.Uptime, tiercatalog.TierNormal), Color: white},
	)
	// The address row ends with where the web UI is, when there is an address.
	addr := data.IPAddress
	if data.UI != "" {
		addr += " " + data.UI
	}
	specs = append(specs, style.RowSpec{Text: addr, Font: fit(addr, tiercatalog.TierSmall), Color: dimmed})

	block := ctx.LayoutRows(0, specs)
	view := style.ViewData{Text: block}
	if hostFace != nil && block.Visible > 0 {
		origin := bridge.TTYToPixel(0, block.OffsetY)
		band := rowBand(origin, block, 0)
		band.Max.X = origin.X + cw
		if s := textlabel.Render(textlabel.Config{
			Text:       data.Hostname,
			Bounds:     band,
			Font:       hostFace,
			Alignment:  textlabel.Center,
			Foreground: data.Accent,
		}); s != nil {
			view.Sprites = append(view.Sprites, *s)
		}
	}
	if len(data.LEDs) > 0 && block.Visible > summaryLabelBandRow {
		view.Sprites = append(view.Sprites, ledRow(ctx, bridge, block, data.LEDs)...)
	}
	return view
}

// ledRow draws one LED per entry, centered as a row in the block's LED band,
// each with its label centered beneath it in the label band.
func ledRow(ctx style.StyleContext, bridge layout.LayoutCalculator, block style.TextBlock, leds []source.LED) []widgets.Sprite {
	// The bands are exactly the rectangles the renderer draws the blank rows in.
	origin := bridge.TTYToPixel(0, block.OffsetY)
	cw := bridge.AvailableContentWidth()
	ledBand, labelBand := rowBand(origin, block, summaryLEDBandRow), rowBand(origin, block, summaryLabelBandRow)
	ledBand.Max.X, labelBand.Max.X = origin.X+cw, origin.X+cw

	small := ctx.Metrics(tiercatalog.TierSmall)
	col := min(cw/len(leds), ledColumnChars*small.Advance())
	left := origin.X + (cw-col*len(leds))/2

	d := led.DiameterForRow(ledBand.Dy())
	face := textsprite.Face(ctx.Catalog(), dashboardFontFamily, tiercatalog.TierSmall)

	var out []widgets.Sprite
	for i, l := range leds {
		x := left + i*col
		at := image.Pt(x+(col-d)/2, ledBand.Min.Y+(ledBand.Dy()-d)/2)
		if s := led.Render(led.Config{
			Diameter:    d,
			Bounds:      image.Rectangle{Min: at, Max: at.Add(image.Pt(d, d))},
			Brightness:  -1.0, // the discrete State, not a brightness
			State:       led.On,
			Foreground:  severityColor(l.Severity, healthOKColor),
			GlowEnabled: true,
		}); s != nil {
			out = append(out, *s)
		}
		if s := textlabel.Render(textlabel.Config{
			Text:       l.Label,
			Bounds:     image.Rect(x, labelBand.Min.Y, x+col, labelBand.Max.Y),
			Font:       face,
			Alignment:  textlabel.Center,
			Foreground: color.RGBA{180, 180, 180, 255},
		}); s != nil {
			out = append(out, *s)
		}
	}
	return out
}

// rowBand is row i's pixel rectangle: the height the row solver gave it,
// stepped from the block origin by each row's height plus the block spacing.
// Its width is left for the caller to set.
func rowBand(origin image.Point, block style.TextBlock, i int) image.Rectangle {
	y := origin.Y
	for _, r := range block.Rows[:i] {
		y += r.Height + block.Spacing
	}
	return image.Rect(origin.X, y, origin.X, y+block.Rows[i].Height)
}
