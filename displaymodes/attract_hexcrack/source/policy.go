package source

import (
	"fmt"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// MaxPassword is the longest password the cracking window takes. It is the
// width of the window's title line; a longer one would shrink to nothing.
const MaxPassword = 24

// Policy holds the hexcrack mode's own knobs.
type Policy struct {
	// Password is the string the scene brute-forces out of the hex wall.
	// Empty leaves it to the scene, which picks one from its pool each run.
	Password string
}

// DefaultPolicy is the hexcrack mode's default policy: the scene picks.
func DefaultPolicy() Policy { return Policy{} }

// valid is why s cannot be drawn, or "". The bitmap faces have no glyphs
// beyond printable ASCII.
func valid(s string) string {
	if len(s) > MaxPassword {
		return fmt.Sprintf("must be at most %d characters", MaxPassword)
	}
	for i := 0; i < len(s); i++ {
		if s[i] < ' ' || s[i] > '~' {
			return "must be printable ASCII"
		}
	}
	return ""
}

// password is the codec of the password key. A stored value that cannot be
// drawn is the default.
func password() policykit.Codec[string] {
	c := policykit.String(valid)
	c.Normalize = func(v, def string) string {
		if valid(v) != "" {
			return def
		}
		return v
	}
	c.Usage = "text"
	return c
}

// Keys are the hexcrack mode's console keys.
var Keys = []policykit.Key[Policy]{
	policykit.Field("password", password(), func(p *Policy) *string { return &p.Password },
		"The string the scene cracks. Printable ASCII, up to 24 characters; empty lets the scene pick one each run.",
		policykit.DefaultText("(random)")),
}
