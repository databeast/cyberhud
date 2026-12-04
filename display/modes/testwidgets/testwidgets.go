package testwidgets

import (
	"image"
	"image/color"
	"image/draw"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "testwidgets",
		Title:    "Test Widgets",
		Category: "Test",
		Summary:  "Cycles through all registered widget types and their variants, showing a demo of each.",
		Order:    93,
	})
}

// displayDuration is how long the gallery shows each entry.
const displayDuration = 8 * time.Second

// Rendering colors.
var (
	colorBackground = color.RGBA{0x00, 0x00, 0x00, 0xFF}
	colorLabel      = color.RGBA{0xFF, 0xFF, 0x00, 0xFF}
)

// Handler implements action.Handler for the testwidgets mode (no-op, non-interactive).
type Handler struct{}

// HandleAction returns a zero-value Result for all actions since the testwidgets
// mode is non-interactive.
func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	return action.Result{}
}

// galleryEntry returns the entry the gallery shows at instant now.
func galleryEntry(now time.Time) entry {
	entries := showcase()
	index := int(now.UnixMilli()/displayDuration.Milliseconds()) % len(entries)
	return entries[index]
}

// labelBand returns the height of the name label drawn above the widget, or 0
// when the label is not drawn.
func labelBand(face font.Face, withLabel bool) int {
	if !withLabel {
		return 0
	}
	return maxInt(8, face.Metrics().RowHeight) + 1
}

// composeFrame paints the panel: an optional name label at the top, and the
// widget sprite placed inside the area below it, clipped to that area.
func composeFrame(hints textlayout.TextHints, face font.Face, label string, area image.Rectangle, sprite *widgets.Sprite) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, hints.PixelWidth, hints.PixelHeight))
	draw.Draw(img, img.Bounds(), &image.Uniform{colorBackground}, image.Point{}, draw.Src)

	if label != "" {
		drawLabel(img, face, label, 2, 1)
	}

	if sprite != nil && sprite.Image != nil {
		src := sprite.Image.Bounds()
		origin := area.Min.Add(sprite.Position)
		dst := image.Rectangle{Min: origin, Max: origin.Add(src.Size())}.Intersect(area)
		draw.Draw(img, dst, sprite.Image, src.Min.Add(dst.Min.Sub(origin)), draw.Over)
	}
	return img
}

// drawLabel draws text at (x, y), cut at the panel's right edge.
func drawLabel(img *image.RGBA, face font.Face, text string, x, y int) {
	m := face.Metrics()
	if m.GlyphAdvance <= 0 {
		return
	}
	if maxChars := (img.Bounds().Dx() - x) / m.GlyphAdvance; len(text) > maxChars {
		text = text[:maxInt(0, maxChars)]
	}
	for _, ch := range text {
		renderGlyph(img, face, ch, x, y, colorLabel)
		x += m.GlyphAdvance
	}
}

// resolveRefFace returns a catalog-validated face for use as the label/reference font.
// Uses TierSmall via hints.Face as the default tier face, falling back to the
// global default font when the catalog is not yet populated or the tier lookup fails.
func resolveRefFace(hints textlayout.TextHints) font.Face {
	if hints.Catalog.PixelWidth() > 0 {
		if face := hints.Face("spleen", tiercatalog.TierSmall); face != nil {
			return face
		}
	}
	return font.Default()
}

// renderGlyph draws a single character at (px, py) using the given font face.
func renderGlyph(img *image.RGBA, face font.Face, ch rune, px, py int, fg color.RGBA) {
	m := face.Metrics()
	bounds := img.Bounds()
	for row := 0; row < m.GlyphHeight; row++ {
		bits := face.GlyphRow(ch, row)
		for col := 0; col < m.GlyphWidth; col++ {
			if bits&(1<<uint(31-col)) != 0 {
				x, y := px+col, py+row
				if x >= bounds.Min.X && x < bounds.Max.X && y >= bounds.Min.Y && y < bounds.Max.Y {
					img.SetRGBA(x, y, fg)
				}
			}
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
