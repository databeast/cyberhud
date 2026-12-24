package source

import (
	"image"
	"image/color"

	fonts "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
)

const splashText = "CYBERHUD"

// splashDuration is the total time the splash is visible (centered on peak).
// The splash fades in for half this duration and fades out for the other half.
const splashPeakThreshold = 0.95 // intensity must be >= this for splash to show

// splashColor is a saturated matrix green for the label.
var splashColor = color.RGBA{0, 255, 50, 255}

// RenderSplash produces a sprite with the "CYBERHUD" text centered on the panel,
// faded by f in the given style (Dissolve for 1-bit panels, Blend otherwise).
// The face parameter is the catalog-validated font resolved through hints.Face.
func RenderSplash(panelWidth, panelHeight int, f texteffect.Fade, st texteffect.FadeStyle, face fonts.Face) *widgets.Sprite {
	if face == nil {
		return nil
	}

	m := face.Metrics()
	textWidth := len(splashText) * m.GlyphAdvance
	textHeight := m.RowHeight

	// If the text doesn't fit the panel width, skip splash rendering.
	if textWidth > panelWidth {
		return nil
	}

	// Center the text on the panel.
	x := (panelWidth - textWidth) / 2
	y := (panelHeight - textHeight) / 2

	img := image.NewRGBA(image.Rect(0, 0, panelWidth, panelHeight))

	for i, ch := range splashText {
		fonts.DrawGlyph(img, face, ch, x+i*m.GlyphAdvance, y, splashColor)
	}
	texteffect.Apply(img, image.Point{}, f, st)

	return &widgets.Sprite{
		Image: img,
		Place: widgets.At(image.Point{}),
		Label: "splash",
	}
}

// SplashFade computes the splash's fade from cycle intensity. It is Gone below
// the threshold; above it the splash fades in as intensity climbs to the peak
// and fades out symmetrically on the way down.
func SplashFade(intensity float64) texteffect.Fade {
	if intensity < splashPeakThreshold {
		return texteffect.Gone
	}
	// Map [threshold, 1.0] to [0, 1]: 0 at the threshold, 1 at the peak.
	return texteffect.FadeFromOpacity((intensity - splashPeakThreshold) / (1.0 - splashPeakThreshold))
}
