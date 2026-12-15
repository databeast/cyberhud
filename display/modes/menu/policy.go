package menu

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/menu/source"
)

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// normalizePolicy ensures the policy fields contain valid values, falling back to defaults.
func normalizePolicy(p source.Policy) source.Policy {
	p.Substyle = menuRegistry.NormalizeSubstyle(p.Substyle)
	return p
}

// menuSnapshotter implements catalog.PolicySnapshotter for the menu mode.
type menuSnapshotter struct{}

// SnapshotPolicy returns the current menu policy as a JSON-serializable map
// using snake_case keys matching the protocol wire format.
func (menuSnapshotter) SnapshotPolicy() map[string]interface{} {
	p := GetPolicy()
	return map[string]interface{}{
		"substyle": p.Substyle,
	}
}

// RestorePolicy applies policy values from a JSON map, running them through
// the same normalization as SetPolicy. Keys use the protocol wire format.
func (menuSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := source.DefaultPolicy()

	if v, ok := data["substyle"]; ok {
		if s, ok := v.(string); ok {
			p.Substyle = s
		}
	}

	SetPolicy(p)
	return nil
}

func init() {
	catalog.RegisterSnapshotter("menu", menuSnapshotter{})
}
