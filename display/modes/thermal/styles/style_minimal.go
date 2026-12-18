package styles

import (
	"image"
	"image/color"
	"image/draw"
	"unicode/utf8"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/scale"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// buildMinimalStyle renders a single large centered temperature for the hottest zone.
// It is the shared BuildFn used by per-resolution styles that want the minimal layout.
func buildMinimalStyle(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return guarded(ctx, v, buildMinimal)
}

// buildMinimal renders the "minimal" style: the highest temperature, as large
// as the panel allows, centered.
//
// The reading is drawn once, as a sprite: in the largest real font that fits
// the content area (ctx.FitFace), then scaled up by the largest whole-number
// factor that still fits. Whole-number scaling keeps every stroke the same
// width; stretching to fill the box would not. When no face fits at all the
// reading falls back to a text row.
func buildMinimal(v source.View, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: thermalPaddingPct})

	highest := v.Zones[0]
	for _, z := range v.Zones[1:] {
		if z.TempC > highest.TempC {
			highest = z
		}
	}

	ec := effectiveCritical(highest, float64(v.CritThreshold))
	sev := severity(highest.TempC, float64(v.WarnThreshold), ec)

	isColor := v.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	tempColor := resolveAccentForTemp(v.FGColor, isColor, sev, nativeFG)

	tempText := formatTemp(highest.TempC, v.Unit)
	var vd style.ViewData

	wOx, wOy := bridge.ContentOrigin()
	ox, oy := int(wOx), int(wOy) // world pixels
	width := bridge.AvailableContentWidth()
	height := bridge.AvailableContentHeight()

	if sprite := minimalReading(ctx, tempText, tempColor, image.Rect(ox, oy, ox+width, oy+height)); sprite != nil {
		vd.Sprites = append(vd.Sprites, *sprite)
		return vd
	}

	// Fallback: a text row in the largest tier that fits, centered.
	ln := lines{text: []string{tempText}, colors: []color.Color{tempColor}}
	block := fitTextBlock(ctx, bridge, ln.text, 0, tiercatalog.TierFull, blockCentered)
	block.emit(&vd, ln)
	vd.Text.Rows[0].X = block.centerX(tempText)
	return vd
}

// minimalReading renders text in the largest face that fits area, scaled up by
// the largest whole-number factor that still fits, centered in area. Returns
// nil when no face fits.
func minimalReading(ctx style.StyleContext, text string, fg color.RGBA, area image.Rectangle) *widgets.Sprite {
	face := textsprite.Fit(ctx.Catalog(), "spleen", text, area.Size())
	if face == nil {
		return nil
	}
	m := face.Metrics()
	n := utf8.RuneCountInString(text)
	textW := (n-1)*m.GlyphAdvance + m.GlyphWidth
	textH := m.GlyphHeight
	if textW <= 0 || textH <= 0 {
		return nil
	}

	label := textlabel.Render(textlabel.Config{
		Text:       text,
		Bounds:     image.Rect(0, 0, textW, textH),
		Font:       face,
		Foreground: fg,
	})
	if label == nil {
		return nil
	}

	// Center on the ink, not the glyph cell: a cell carries blank rows (the
	// descender band) that would pull the digits off center.
	img := cropToInk(label.Image)
	ink := img.Bounds().Size()
	k := min(area.Dx()/ink.X, area.Dy()/ink.Y)
	if k > 1 {
		img = scale.NearestNeighbor(img, ink.X*k, ink.Y*k)
	}
	size := img.Bounds().Size()
	return &widgets.Sprite{
		Image: widgets.RGBA(img),
		Place: widgets.At(image.Pt(area.Min.X+(area.Dx()-size.X)/2, area.Min.Y+(area.Dy()-size.Y)/2)),
		Label: "thermal-minimal",
	}
}

// cropToInk returns the smallest 0-origin copy of img holding every pixel with
// nonzero alpha, or img itself when it has no ink.
func cropToInk(img image.Image) image.Image {
	b := img.Bounds()
	ink := image.Rectangle{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if ink.Empty() {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, ink.Dx(), ink.Dy()))
	draw.Draw(out, out.Bounds(), img, ink.Min, draw.Src)
	return out
}
