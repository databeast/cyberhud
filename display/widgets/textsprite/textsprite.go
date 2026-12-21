// Package textsprite gives a style the faces it rasterizes text into a sprite
// with: a label on an LED, a hero name, a badge. Text the renderer draws as
// rows never comes here; it is laid out with StyleContext.LayoutRows.
package textsprite

import (
	"image"

	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/surface/tierselect"
)

// Face is the face of family at tier in the region's catalog, or nil where
// the region has no catalog. It never panics: it is called while a frame is
// being built.
func Face(cat tiercatalog.Catalog, family string, tier tiercatalog.Tier) font.Face {
	if cat.PixelWidth() <= 0 {
		return nil
	}
	face, _ := tierselect.TrySelect(cat, tierselect.Request{Family: family, Tier: tier})
	return face
}

// Fit is the largest face of family that renders text whole inside a box of
// the given pixel size, or nil when even the smallest does not.
//
// Such text is not bound by the region's catalog, whose every tier must fit
// a minimum number of characters across the whole panel: a four-letter label
// in a 46px circle on an 80px panel can use a far larger face than that floor
// allows. Fit builds a catalog for the box itself, with the minimum character
// count set to the text's length, so the face comes from the same tier and
// family selection the rest of the display uses, sized for where the text
// actually goes. cat is the region's catalog, which the box's stands in for.
func Fit(cat tiercatalog.Catalog, family, text string, box image.Point) font.Face {
	_ = cat
	n := len([]rune(text))
	if n == 0 || box.X <= 0 || box.Y <= 0 {
		return nil
	}
	boxCat, err := tiercatalog.Build(tiercatalog.Params{PixelWidth: box.X, PixelHeight: box.Y, MinChars: n})
	if err != nil {
		return nil // nothing registered fits this many characters in the box
	}
	tiers := boxCat.Tiers() // ascending
	for i := len(tiers) - 1; i >= 0; i-- {
		face, _ := tierselect.TrySelect(boxCat, tierselect.Request{Family: family, Tier: tiers[i]})
		if face == nil {
			continue
		}
		m := face.Metrics()
		if m.GlyphAdvance <= 0 || m.GlyphHeight > box.Y {
			continue
		}
		if layout.NewMetrics(m.GlyphAdvance, m.GlyphWidth, m.RowHeight, font.ID(face.ID())).Fits(text, box.X) {
			return face
		}
	}
	return nil
}
