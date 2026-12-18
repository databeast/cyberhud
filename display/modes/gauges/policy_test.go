package gauges

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

// A stored policy with values out of range is repaired: unknown names take
// their defaults, an empty range is widened and counts are clamped.
func TestNormalizePolicy(t *testing.T) {
	p := policy.Normalize(source.Policy{
		Shape:      "bogus",
		LabelTier:  "bogus",
		Accent:     "bogus",
		DefaultMin: 10,
		DefaultMax: 10,
		Columns:    -1,
		Rows:       -2,
		TileGapPx:  -3,
		PaddingPct: 40,
	})

	if p.Shape != "auto" {
		t.Fatalf("Shape=%q, want auto", p.Shape)
	}
	if p.LabelTier != "normal" {
		t.Fatalf("LabelTier=%q, want normal", p.LabelTier)
	}
	if p.Accent != "cyan" {
		t.Fatalf("Accent=%q, want cyan", p.Accent)
	}
	if p.DefaultMax <= p.DefaultMin {
		t.Fatalf("DefaultMax=%v must be greater than DefaultMin=%v", p.DefaultMax, p.DefaultMin)
	}
	if p.Columns != 0 || p.Rows != 0 || p.TileGapPx != 0 || p.PaddingPct != 25 {
		t.Fatalf("unexpected clamping result: %#v", p)
	}
}
