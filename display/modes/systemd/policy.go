package systemd

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/modes/systemd/styles"
	"github.com/databeast/cyberhud/display/wallpaper"
)

// policy is the mode's live policy; source.Keys declares it.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    "systemd",
	Default: source.DefaultPolicy,
	Keys:    source.Keys,
})

// GetPolicy returns the current policy.
func GetPolicy() source.Policy { return policy.Get() }

// SetPolicy replaces the policy, normalizing it first.
func SetPolicy(p source.Policy) { policy.Set(p) }

// wallpaperDefault is the boot ladder's moving floor: the grid with the warm
// shimmer, in the mode's accent. Mono panels get the grid alone (a lone mote
// beside the small fonts they run reads as part of a glyph), and panels too
// small to spare the pixels get none.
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
	policy.Register("Query or set systemd display options.")
	wallpaper.Decoration.RegisterModeDefault("systemd", wallpaperDefault)
}
