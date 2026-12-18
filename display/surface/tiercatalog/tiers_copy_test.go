package tiercatalog_test

import (
	"reflect"
	"testing"

	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Tiers is the canonical ascending order. A caller that sorts, reverses or
// edits the slice it gets back must not change what every later caller sees.
func TestTiersReturnsACopyOfTheCanonicalOrder(t *testing.T) {
	cat, err := tiercatalog.Build(tiercatalog.Params{PixelWidth: 400, PixelHeight: 300})
	if err != nil {
		t.Fatal(err)
	}
	want := cat.Tiers()
	if len(want) == 0 || want[0] != tiercatalog.TierSmall || want[len(want)-1] != tiercatalog.TierFull {
		t.Fatalf("Tiers() = %v, want ascending from small to full", want)
	}

	scribble := cat.Tiers()
	for i := range scribble {
		scribble[i] = tiercatalog.Tier("scribbled")
	}
	scribble[0], scribble[len(scribble)-1] = scribble[len(scribble)-1], scribble[0]

	if got := cat.Tiers(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Tiers() = %v after a caller edited its copy, want %v", got, want)
	}
	// A catalog that was never built has no entries, so no tiers.
	if got := (tiercatalog.Catalog{}).Tiers(); len(got) != 0 {
		t.Fatalf("zero Catalog Tiers() = %v, want none", got)
	}
}
