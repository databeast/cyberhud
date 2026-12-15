package source

import (
	"fmt"

	"github.com/databeast/cyberhud/display/catalog"
)

// AllowedFGColors lists all valid fgcolor policy values.
var AllowedFGColors = []string{"cyan", "green", "amber", "red", "white", "none"}

// Policy captures all runtime-configurable parameters for the GPIO mode.
type Policy struct {
	Color   bool   // whether to color-code live and idle functions
	FGColor string // "cyan", "green", "amber", "red", "white", "none"
}

func (p Policy) Options() []catalog.OptionDefinition {
	return []catalog.OptionDefinition{
		{Key: "color", Type: "bool", Summary: "Whether to color-code live and idle functions.", Default: "true", Allowed: []string{"true", "false"}},
		{Key: "fgcolor", Type: "string", Summary: "Accent color for live functions.", Default: "cyan", Allowed: AllowedFGColors},
	}
}

// DefaultPolicy returns the default GPIO policy.
func DefaultPolicy() Policy {
	return Policy{Color: true, FGColor: "cyan"}
}

func (p Policy) Fingerprint() string {
	return fmt.Sprintf("%v|%s", p.Color, p.FGColor)
}

func (p Policy) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"color":   p.Color,
		"fgcolor": p.FGColor,
	}
}
