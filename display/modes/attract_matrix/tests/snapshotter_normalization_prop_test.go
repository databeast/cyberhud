package tests

import (
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/attract_matrix"
	"pgregory.net/rapid"
)

// For any values, out-of-range ones included, restoring them from a
// persisted map gives the same policy as setting them directly: both paths
// normalize alike.
func TestProperty_RestoreNormalizationEquivalence(t *testing.T) {
	snap := catalog.Snapshotter("attract_matrix")
	if snap == nil {
		t.Fatal("attract_matrix registers no policy snapshotter")
	}
	defer attract_matrix.SetPolicy(attract_matrix.DefaultPolicy())
	rapid.Check(t, func(rt *rapid.T) {
		raw := attract_matrix.Policy{
			MinSpeed:       rapid.Float64Range(-10.0, 100.0).Draw(rt, "minSpeed"),
			MaxSpeed:       rapid.Float64Range(-10.0, 200.0).Draw(rt, "maxSpeed"),
			TrailLength:    rapid.IntRange(-50, 256).Draw(rt, "trailLength"),
			Density:        rapid.Float64Range(-1.0, 5.0).Draw(rt, "density"),
			ShowBackground: rapid.Bool().Draw(rt, "showBackground"),
		}

		attract_matrix.SetPolicy(attract_matrix.DefaultPolicy())
		if err := snap.RestorePolicy(map[string]any{
			"min_speed":       raw.MinSpeed,
			"max_speed":       raw.MaxSpeed,
			"trail_length":    raw.TrailLength,
			"density":         raw.Density,
			"show_background": raw.ShowBackground,
		}); err != nil {
			t.Fatalf("RestorePolicy failed: %v", err)
		}
		restored := attract_matrix.GetPolicy()

		attract_matrix.SetPolicy(raw)
		if direct := attract_matrix.GetPolicy(); restored != direct {
			t.Fatalf("RestorePolicy gave %+v, SetPolicy gave %+v (raw %+v)", restored, direct, raw)
		}
	})
}
