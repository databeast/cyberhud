package tests

import (
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/attract_bokeh"
	"github.com/databeast/cyberhud/display/modes/attract_bokeh/source"
	"pgregory.net/rapid"
)

// For any values, out-of-range ones included, restoring them from a
// persisted map gives the same policy as setting them directly: both paths
// normalize alike.
func TestProperty_RestoreNormalizationEquivalence(t *testing.T) {
	snap := catalog.Snapshotter("attract_bokeh")
	if snap == nil {
		t.Fatal("attract_bokeh registers no policy snapshotter")
	}
	defer attract_bokeh.SetPolicy(attract_bokeh.DefaultPolicy())
	rapid.Check(t, func(rt *rapid.T) {
		knobs := source.Policy{
			Speed:        rapid.Float64Range(-5.0, 20.0).Draw(rt, "speed"),
			Density:      rapid.Float64Range(-1.0, 5.0).Draw(rt, "density"),
			SizeVariance: rapid.Float64Range(-2.0, 3.0).Draw(rt, "sizeVariance"),
			Saturation:   rapid.Float64Range(-2.0, 3.0).Draw(rt, "saturation"),
		}

		attract_bokeh.SetPolicy(attract_bokeh.DefaultPolicy())
		if err := snap.RestorePolicy(map[string]any{
			"speed":         knobs.Speed,
			"density":       knobs.Density,
			"size_variance": knobs.SizeVariance,
			"saturation":    knobs.Saturation,
		}); err != nil {
			t.Fatalf("RestorePolicy failed: %v", err)
		}
		restored := attract_bokeh.GetPolicy().Knobs

		p := attract_bokeh.DefaultPolicy()
		p.Knobs = knobs
		attract_bokeh.SetPolicy(p)
		direct := attract_bokeh.GetPolicy().Knobs

		if restored != direct {
			t.Fatalf("RestorePolicy gave %+v, SetPolicy gave %+v (raw %+v)", restored, direct, knobs)
		}
	})
}
