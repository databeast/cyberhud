package style_test

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// A short label in a box much larger than the region catalog's text size gets
// a face larger than the catalog allows, and that face still fits the box.
func TestFitFace_ExceedsRegionCatalogForSmallLabel(t *testing.T) {
	ctx := fitCtx(t, 80, 160)
	box := image.Pt(36, 23)
	face := ctx.FitFace("spleen", "CPU0", box)
	if face == nil {
		t.Fatal("a 4-character label should fit a 36x23 box")
	}
	m := face.Metrics()
	if w := 3*m.GlyphAdvance + m.GlyphWidth; w > box.X || m.GlyphHeight > box.Y {
		t.Fatalf("face %s (%dx%d, adv %d) does not fit %v", face.ID(), m.GlyphWidth, m.GlyphHeight, m.GlyphAdvance, box)
	}
	region := ctx.Metrics(tiercatalog.TierFull).RowHeight()
	if m.GlyphHeight <= ctx.FontCatalog().Entry(tiercatalog.TierFull).GlyphHeight {
		t.Errorf("face %s (height %d) is no larger than the region catalog's largest tier (row %d)", face.ID(), m.GlyphHeight, region)
	}
}

// Nothing fits a box too small for any glyph, and empty text has no face.
func TestFitFace_NilWhenNothingFits(t *testing.T) {
	ctx := fitCtx(t, 80, 160)
	if f := ctx.FitFace("spleen", "CPU0", image.Pt(6, 4)); f != nil {
		t.Errorf("expected nil for a 6x4 box, got %s", f.ID())
	}
	if f := ctx.FitFace("spleen", "", image.Pt(40, 40)); f != nil {
		t.Errorf("expected nil for empty text, got %s", f.ID())
	}
}
