package source

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Policy captures all runtime-configurable parameters for the GPIO mode.
type Policy struct {
	Color   bool                   // whether to color-code live and idle functions
	FGColor sharedcolor.AccentName // accent for live functions
}

// DefaultPolicy returns the default GPIO policy.
func DefaultPolicy() Policy {
	return Policy{Color: true, FGColor: "cyan"}
}

// FGColors is the fgcolor codec: the standard accents.
var FGColors = policykit.Enum(sharedcolor.StandardAccents...)

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("color", policykit.Bool(), func(p *Policy) *bool { return &p.Color },
		"Whether to color-code live and idle functions."),
	policykit.Field("fgcolor", FGColors, func(p *Policy) *sharedcolor.AccentName { return &p.FGColor },
		"Accent color for live functions."),
}
