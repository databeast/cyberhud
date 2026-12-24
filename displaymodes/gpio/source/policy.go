package source

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Policy captures all runtime-configurable parameters for the GPIO mode.
type Policy struct {
	Color   bool                   // whether to color-code live and idle functions
	FGColor sharedcolor.AccentName // accent for live functions
	// Substyle is "" (automatic) or one of the registry's sub-styles.
	Substyle string
	// Dwell is how long each page of a list too long for the panel stays up.
	Dwell time.Duration
}

// DefaultDwell is the default time a page of the list stays up.
const DefaultDwell = 2 * time.Second

// DefaultPolicy returns the default GPIO policy.
func DefaultPolicy() Policy {
	return Policy{Color: true, FGColor: "cyan", Dwell: DefaultDwell}
}

// FGColors is the fgcolor codec: the standard accents.
var FGColors = policykit.Enum(sharedcolor.StandardAccents...)

// Keys is the policy's declaration, less the substyle key: its values come
// from the mode's style registry, so the mode adds it.
var Keys = []policykit.Key[Policy]{
	policykit.Field("color", policykit.Bool(), func(p *Policy) *bool { return &p.Color },
		"Whether to color-code live and idle functions."),
	policykit.Field("fgcolor", FGColors, func(p *Policy) *sharedcolor.AccentName { return &p.FGColor },
		"Accent color for live functions."),
	policykit.Field("dwell", policykit.DurationS(time.Second, time.Minute), func(p *Policy) *time.Duration { return &p.Dwell },
		"Seconds each page of a list too long for the panel stays up."),
}
