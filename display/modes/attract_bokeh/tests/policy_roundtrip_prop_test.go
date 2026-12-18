package tests

import (
	"encoding/json"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/attract_bokeh"
	"github.com/databeast/cyberhud/display/modes/attract_bokeh/source"
	"pgregory.net/rapid"
)

// For any bokeh policy within bounds, the persisted snapshot, written to
// JSON and read back, restores the same policy.
func TestProperty_PolicySerializationRoundTrip(t *testing.T) {
	snap := catalog.Snapshotter("attract_bokeh")
	if snap == nil {
		t.Fatal("attract_bokeh registers no policy snapshotter")
	}
	defer attract_bokeh.SetPolicy(attract_bokeh.DefaultPolicy())
	rapid.Check(t, func(rt *rapid.T) {
		p := attract_bokeh.DefaultPolicy()
		p.Knobs = source.Policy{
			Speed:        rapid.Float64Range(0.1, 10.0).Draw(rt, "speed"),
			Density:      rapid.Float64Range(0.1, 1.0).Draw(rt, "density"),
			SizeVariance: rapid.Float64Range(0.0, 1.0).Draw(rt, "sizeVariance"),
			Saturation:   rapid.Float64Range(0.0, 1.0).Draw(rt, "saturation"),
		}
		attract_bokeh.SetPolicy(p)
		original := attract_bokeh.GetPolicy() // as normalized

		jsonBytes, err := json.Marshal(snap.SnapshotPolicy())
		if err != nil {
			t.Fatalf("json.Marshal failed: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		attract_bokeh.SetPolicy(attract_bokeh.DefaultPolicy())
		if err := snap.RestorePolicy(decoded); err != nil {
			t.Fatalf("RestorePolicy failed: %v", err)
		}
		if got := attract_bokeh.GetPolicy(); got.Knobs != original.Knobs {
			t.Fatalf("restored knobs %+v, want %+v", got.Knobs, original.Knobs)
		}
	})
}
