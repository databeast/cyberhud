package source

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Policy holds runtime-configurable parameters for the dashboard mode.
type Policy struct {
	ColorAccent sharedcolor.AccentName // uptime heartbeat accent
}

// DefaultPolicy returns the default dashboard policy.
func DefaultPolicy() Policy {
	return Policy{
		ColorAccent: "green",
	}
}

// Accents is the color_accent codec: the standard accents.
var Accents = policykit.Enum(sharedcolor.StandardAccents...)

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("color_accent", Accents, func(p *Policy) *sharedcolor.AccentName { return &p.ColorAccent },
		"Uptime heartbeat accent color."),
}
