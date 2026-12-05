package attract_geometric

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// geometricSnapshotter implements catalog.PolicySnapshotter for the attract_geometric mode.
type geometricSnapshotter struct{}

// SnapshotPolicy returns the current geometric policy as a JSON-serializable map
// using snake_case keys matching the protocol wire format.
func (geometricSnapshotter) SnapshotPolicy() map[string]interface{} {
	return GetPolicy().ToMap()
}

// RestorePolicy applies policy values from a JSON map, running them through
// the same normalization as SetPolicy. Keys use the protocol wire format.
func (geometricSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := DefaultPolicy()
	for key, field := range map[string]*float64{
		"speed":          &p.Speed,
		"density":        &p.Density,
		"glow_intensity": &p.GlowIntensity,
		"fragment_rate":  &p.FragmentRate,
	} {
		if v, ok := data[key]; ok {
			if f, ok := cmdutil.ToFloat64(v); ok {
				*field = f
			}
		}
	}
	SetPolicy(p)
	return nil
}

func init() {
	catalog.RegisterSnapshotter("attract_geometric", geometricSnapshotter{})
}
