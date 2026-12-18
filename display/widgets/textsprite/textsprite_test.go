package textsprite_test

import (
	"image"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
)

func catalog(t *testing.T, w, h int) tiercatalog.Catalog {
	t.Helper()
	cat, err := tiercatalog.Build(tiercatalog.Params{PixelWidth: w, PixelHeight: h})
	if err != nil {
		t.Fatalf("build catalog: %v", err)
	}
	return cat
}

// A short label in a box much larger than the region catalog's text size gets
// a face larger than the catalog allows, and that face still fits the box.
func TestFit_ExceedsRegionCatalogForSmallLabel(t *testing.T) {
	cat := catalog(t, 80, 160)
	box := image.Pt(36, 23)
	face := textsprite.Fit(cat, "spleen", "CPU0", box)
	if face == nil {
		t.Fatal("a 4-character label should fit a 36x23 box")
	}
	m := face.Metrics()
	if w := 3*m.GlyphAdvance + m.GlyphWidth; w > box.X || m.GlyphHeight > box.Y {
		t.Fatalf("face %s (%dx%d, adv %d) does not fit %v", face.ID(), m.GlyphWidth, m.GlyphHeight, m.GlyphAdvance, box)
	}
	if m.GlyphHeight <= cat.Entry(tiercatalog.TierFull).GlyphHeight {
		t.Errorf("face %s (height %d) is no larger than the region catalog's largest tier", face.ID(), m.GlyphHeight)
	}
}

func TestFaceIsNilWithoutACatalogAndResolvesWithOne(t *testing.T) {
	if f := textsprite.Face(tiercatalog.Catalog{}, "spleen", tiercatalog.TierNormal); f != nil {
		t.Fatalf("an empty catalog returned face %v", f.ID())
	}

	cat := catalog(t, 480, 320)
	family := cat.Entry(tiercatalog.TierNormal).FontID
	if i := strings.Index(family, "-"); i > 0 {
		family = family[:i]
	}
	f := textsprite.Face(cat, family, tiercatalog.TierNormal)
	if f == nil {
		t.Fatalf("no face for family %q on a built catalog", family)
	}
	if !strings.HasPrefix(strings.ToLower(string(f.ID())), strings.ToLower(family)) {
		t.Errorf("face %q is not from family %q", f.ID(), family)
	}
}

// Nothing fits a box too small for any glyph, and empty text has no face.
func TestFit_NilWhenNothingFits(t *testing.T) {
	cat := catalog(t, 80, 160)
	if f := textsprite.Fit(cat, "spleen", "CPU0", image.Pt(6, 4)); f != nil {
		t.Errorf("expected nil for a 6x4 box, got %s", f.ID())
	}
	if f := textsprite.Fit(cat, "spleen", "", image.Pt(40, 40)); f != nil {
		t.Errorf("expected nil for empty text, got %s", f.ID())
	}
}
