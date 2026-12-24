package power

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/wallpaper"
	"github.com/databeast/cyberhud/displaymodes/power/source"
	"github.com/databeast/cyberhud/displaymodes/power/styles"
)

// Policy is the power mode's configuration.
type Policy = source.Policy

// policy is the mode's live policy: source.Keys, and the substyle key, whose
// values come from the registry, which the source package cannot see.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "power",
	Default: source.DefaultPolicy,
	// A changed gauge is reopened by the sampler on its next sample.
	OnChange: func(prev, next Policy) {
		if prev.Gauge != next.Gauge {
			source.Configure(next.Gauge)
		}
	},
	Keys: append([]policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(powerRegistry.Substyles(), powerRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks the overview."),
	}, source.Keys...),
})

// wallpaperDefault is the mode's floor: the drifting grid with a warm shimmer
// in the accent, which the wallpaper_* keys change or turn off like any
// mode's. Mono panels get the grid alone, and panels too small to spare the
// pixels get none.
func wallpaperDefault(p decorations.Panel) decorations.Values {
	t := "grid-shimmer"
	switch {
	case min(p.Width, p.Height) < styles.TinyPanel:
		t = string(wallpaper.None)
	case p.Mono:
		t = "grid"
	}
	return decorations.Values{wallpaper.KeyType: t, wallpaper.KeyColor: string(decorations.Accent)}
}

func init() {
	wallpaper.Decoration.RegisterModeDefault("power", wallpaperDefault)
}

// GetPolicy returns the current power policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the power policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }

// DefaultPolicy returns the default power policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }
