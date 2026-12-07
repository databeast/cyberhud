package attract_slogans

import (
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/styles"
	"github.com/databeast/cyberhud/display/wallpaper"
)

// slogansSnapshotter implements catalog.PolicySnapshotter for the mode.
type slogansSnapshotter struct{}

func (slogansSnapshotter) SnapshotPolicy() map[string]interface{} {
	return GetPolicy().ToMap()
}

func (slogansSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := source.DefaultPolicy()
	for key, dst := range map[string]*string{"style": &p.Style, "palette": &p.Palette, "order": &p.Order} {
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

// wallpaperDefault is the synthwave horizon in the palette's accent, rolling
// beneath the slogans. Panels too small to spare the pixels get none.
func wallpaperDefault(p decorations.Panel) decorations.Values {
	t := "horizon"
	if min(p.Width, p.Height) < styles.TinyPanel {
		t = string(wallpaper.None)
	}
	return decorations.Values{wallpaper.KeyType: t, wallpaper.KeyColor: string(decorations.Accent)}
}

func init() {
	catalog.RegisterSnapshotter(modeID, slogansSnapshotter{})
	wallpaper.Decoration.RegisterModeDefault(modeID, wallpaperDefault)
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
	if p.Style == source.AutoStyle || (p.Style != "" && slogansRegistry.Lookup(p.Style) == nil) {
		p.Style = ""
	}
	p.Palette = strings.ToLower(strings.TrimSpace(p.Palette))
	if !isAllowed(p.Palette, source.AllowedPalettes) {
		p.Palette = d.Palette
	}
	p.Order = strings.ToLower(strings.TrimSpace(p.Order))
	if !isAllowed(p.Order, source.AllowedOrders) {
		p.Order = d.Order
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
