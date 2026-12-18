package tiercatalog_test

import (
	"testing"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// A face registered by name (the matrix rain's katakana, the icon font) is
// never a text tier, at any panel size: only a mode that asks for it by name
// or family gets it.
func TestCatalogNeverHoldsNamedFaces(t *testing.T) {
	text := map[string]bool{}
	for _, f := range font.List() {
		text[f.ID()] = true
	}
	tiers := []tiercatalog.Tier{
		tiercatalog.TierSmall, tiercatalog.TierNormal, tiercatalog.TierLarge,
		tiercatalog.TierHuge, tiercatalog.TierColossal, tiercatalog.TierFull,
	}
	for _, size := range [][2]int{
		{32, 128}, {128, 32}, {128, 64}, {128, 128}, {240, 135}, {240, 240},
		{320, 240}, {480, 320}, {800, 480},
	} {
		cat, err := tiercatalog.Build(tiercatalog.Params{
			PixelWidth: size[0], PixelHeight: size[1],
			MinChars: tiercatalog.LegibilityMinChars, PPI: 96, AllowRelaxedMinChars: true,
		})
		if err != nil {
			t.Fatalf("%dx%d: %v", size[0], size[1], err)
		}
		for _, tier := range tiers {
			if id := cat.Entry(tier).FontID; id != "" && !text[id] {
				t.Errorf("%dx%d tier %s is %q, which is not a text face", size[0], size[1], tier, id)
			}
		}
	}
}
