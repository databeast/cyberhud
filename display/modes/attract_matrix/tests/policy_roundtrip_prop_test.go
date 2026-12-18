package tests

import (
	"encoding/json"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/attract_matrix"
	"pgregory.net/rapid"
)

// For any matrix policy within bounds, the persisted snapshot, written to
// JSON and read back, restores the same policy.
func TestProperty_PolicySerializationRoundTrip(t *testing.T) {
	snap := catalog.Snapshotter("attract_matrix")
	if snap == nil {
		t.Fatal("attract_matrix registers no policy snapshotter")
	}
	defer attract_matrix.SetPolicy(attract_matrix.DefaultPolicy())
	rapid.Check(t, func(rt *rapid.T) {
		minSpeed := rapid.Float64Range(0.1, 50.0).Draw(rt, "minSpeed")
		attract_matrix.SetPolicy(attract_matrix.Policy{
			MinSpeed:       minSpeed,
			MaxSpeed:       rapid.Float64Range(minSpeed, 100.0).Draw(rt, "maxSpeed"),
			TrailLength:    rapid.IntRange(4, 128).Draw(rt, "trailLength"),
			Density:        rapid.Float64Range(0.1, 1.0).Draw(rt, "density"),
			ShowBackground: rapid.Bool().Draw(rt, "showBackground"),
		})
		original := attract_matrix.GetPolicy() // as normalized

		jsonBytes, err := json.Marshal(snap.SnapshotPolicy())
		if err != nil {
			t.Fatalf("json.Marshal failed: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		attract_matrix.SetPolicy(attract_matrix.DefaultPolicy())
		if err := snap.RestorePolicy(decoded); err != nil {
			t.Fatalf("RestorePolicy failed: %v", err)
		}
		if got := attract_matrix.GetPolicy(); got != original {
			t.Fatalf("restored %+v, want %+v", got, original)
		}
	})
}
