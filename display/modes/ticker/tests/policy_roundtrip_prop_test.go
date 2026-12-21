package tests

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/ticker"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"pgregory.net/rapid"
)

// For any ticker policy within bounds, the persisted snapshot, written to
// JSON and read back, restores the same policy.
func TestProperty_PolicySerializationRoundTrip(t *testing.T) {
	snap := catalog.Snapshotter("ticker")
	if snap == nil {
		t.Fatal("ticker registers no policy snapshotter")
	}
	defer ticker.SetPolicy(ticker.DefaultPolicy())
	rapid.Check(t, func(rt *rapid.T) {
		ticker.SetPolicy(ticker.Policy{
			Font:       rapid.SampledFrom([]string{"auto", "spleen-8x16", "spleen-16x32"}).Draw(rt, "font"),
			FontTier:   rapid.SampledFrom(source.AllowedFontTiers).Draw(rt, "fontTier"),
			LineMode:   rapid.SampledFrom([]string{textlayout.LineModeTruncate, textlayout.LineModeClip}).Draw(rt, "lineMode"),
			Direction:  rapid.SampledFrom([]string{textlayout.TickerDirectionVertical, "horizontal", textlayout.TickerDirectionNone}).Draw(rt, "direction"),
			AutoScroll: time.Duration(rapid.IntRange(0, 5000).Draw(rt, "autoScrollMS")) * time.Millisecond,
			Accent:     rapid.SampledFrom([]string{"cyan", "green", "amber", "red", "white", "none"}).Draw(rt, "accent"),
		})
		original := ticker.PolicySnapshot() // as normalized

		jsonBytes, err := json.Marshal(snap.SnapshotPolicy())
		if err != nil {
			t.Fatalf("json.Marshal failed: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		ticker.SetPolicy(ticker.DefaultPolicy())
		if err := snap.RestorePolicy(decoded); err != nil {
			t.Fatalf("RestorePolicy failed: %v", err)
		}
		if got := ticker.PolicySnapshot(); got != original {
			t.Fatalf("restored %+v, want %+v", got, original)
		}
	})
}
