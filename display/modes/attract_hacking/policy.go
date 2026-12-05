package attract_hacking

import (
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/attract_hacking/source"
)

// hackingSnapshotter implements catalog.PolicySnapshotter for the mode.
type hackingSnapshotter struct{}

func (hackingSnapshotter) SnapshotPolicy() map[string]interface{} {
	return GetPolicy().ToMap()
}

func (hackingSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := source.DefaultPolicy()
	for key, dst := range map[string]*string{"style": &p.Style, "flavor": &p.Flavor} {
		if s, ok := data[key].(string); ok {
			*dst = s
		}
	}
	if n, ok := cmdutil.ToInt(data["dwell"]); ok {
		p.Dwell = n
	}
	for _, k := range source.EffectKeys {
		if b, ok := data[k.Key()].(bool); ok {
			k.Set(&p.Effects, b)
		}
	}
	SetPolicy(p)
	return nil
}

func init() {
	catalog.RegisterSnapshotter(modeID, hackingSnapshotter{})
}

var policyState = struct {
	sync.RWMutex
	policy source.Policy
}{
	policy: source.DefaultPolicy(),
}

// GetPolicy returns the current policy.
func GetPolicy() source.Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return policyState.policy
}

// SetPolicy replaces the policy, normalizing it first.
func SetPolicy(p source.Policy) {
	policyState.Lock()
	defer policyState.Unlock()
	policyState.policy = normalizePolicy(p)
}

// DefaultPolicy returns the default policy.
func DefaultPolicy() source.Policy { return source.DefaultPolicy() }

func normalizePolicy(p source.Policy) source.Policy {
	d := source.DefaultPolicy()
	p.Style = strings.ToLower(strings.TrimSpace(p.Style))
	if p.Style == source.AutoStyle || (p.Style != "" && hackingRegistry.Lookup(p.Style) == nil) {
		p.Style = ""
	}
	p.Flavor = strings.ToLower(strings.TrimSpace(p.Flavor))
	if !isAllowed(p.Flavor, source.AllowedFlavors) {
		p.Flavor = d.Flavor
	}
	p.Dwell = clampDwell(p.Dwell)
	return p
}

func isAllowed(value string, allowed []string) bool {
	for _, a := range allowed {
		if value == a {
			return true
		}
	}
	return false
}
