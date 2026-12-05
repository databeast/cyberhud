package styles

import (
	"image"
	"image/color"
	"image/draw"
	"unicode/utf8"

	"github.com/databeast/cyberhud/display/modes/thermal/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/scale"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// buildMinimalStyle renders a single large centered temperature for the hottest zone.
// It is the shared BuildFn used by per-resolution styles that want the minimal layout.
func buildMinimalStyle(snapshot source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	if len(snapshot.Zones) == 0 {
		return style.ViewData{Items: []string{"no thermal data"}}
	}
	result := buildMinimal(snapshot, pol, ctx)
	// Guard: a view needs either a text row or a sprite.
	if len(result.Sprites) == 0 && (len(result.Items) == 0 || allEmptyItems(result.Items)) {
		result.Items = []string{"thermal"}
	}
	return result
}

// buildMinimal renders the "minimal" style: the highest temperature, as large
// as the panel allows, centered.
//
// The reading is drawn once, as a sprite: in the largest real font that fits
// the content area (ctx.FitFace), then scaled up by the largest whole-number
// factor that still fits. Whole-number scaling keeps every stroke the same
// width; stretching to fill the box would not. When no face fits at all the
// reading falls back to a text row.
func buildMinimal(snap source.ThermalSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 5})

	highest := snap.Zones[0]
	for _, z := range snap.Zones[1:] {
		if z.TempC > highest.TempC {
			highest = z
		}
	}

	ec := effectiveCritical(highest, float64(pol.CritThreshold))
	sev := severity(highest.TempC, float64(pol.WarnThreshold), ec)

	isColor := pol.FGColor != "none"
	nativeFG := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	tempColor := resolveAccentForTemp(pol.FGColor, isColor, sev, nativeFG)

	tempText := formatTemp(highest.TempC, pol.Unit)
	vd := style.ViewData{PaddingPct: 5}

	ox, oy := bridge.ContentOrigin()
	width := bridge.AvailableContentWidth()
	height := bridge.AvailableContentHeight()

	if sprite := minimalReading(ctx, tempText, tempColor, image.Rect(ox, oy, ox+width, oy+height)); sprite != nil {
		vd.Sprites = append(vd.Sprites, *sprite)
		return vd
	}

	// Fallback: a text row in the largest tier that fits, centered.
	vd.Items = []string{tempText}
	vd.Colors = []color.Color{tempColor}
	block := fitTextBlock(ctx, bridge, vd.Items, 0, tiercatalog.TierFull, blockCentered)
	block.apply(&vd)
	vd.LineOffsets = []layout.TTYX{block.centerX(tempText)}
	return vd
}

// minimalReading renders text in the largest face that fits area, scaled up by
// the largest whole-number factor that still fits, centered in area. Returns
// nil when no face fits.
func minimalReading(ctx style.StyleContext, text string, fg color.RGBA, area image.Rectangle) *widgets.Sprite {
	face := ctx.FitFace("spleen", text, area.Size())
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
		Image:    img,
		Position: image.Pt(area.Min.X+(area.Dx()-size.X)/2, area.Min.Y+(area.Dy()-size.Y)/2),
		Label:    "thermal-minimal",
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
