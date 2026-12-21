package source

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// Policy controls the cube's color.
type Policy struct {
	BaseColor string
}

// DefaultPolicy is the cube's default policy.
func DefaultPolicy() Policy { return Policy{BaseColor: "cyan"} }

// baseColor is a named accent or #RRGGBB, stored lowercased. A stored value
// that does not parse is the default.
func baseColor() policykit.Codec[string] {
	c := policykit.String(nil)
	c.Parse = func(s string) (string, error) {
		v, _, err := ParseBaseColor(s)
		return v, err
	}
	c.Usage = "name|#RRGGBB"
	c.Normalize = func(v, def string) string {
		if n, _, err := ParseBaseColor(v); err == nil {
			return n
		}
		return strings.ToLower(strings.TrimSpace(def))
	}
	return c
}

// Keys are the cube's console keys.
var Keys = []policykit.Key[Policy]{
	policykit.Field("base_color", baseColor(), func(p *Policy) *string { return &p.BaseColor },
		"Named accent color or #RRGGBB cube color."),
}
