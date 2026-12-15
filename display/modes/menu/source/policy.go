package source

import (
	"fmt"

	"github.com/databeast/cyberhud/display/catalog"
)

// Policy captures all runtime-configurable parameters for the menu mode.
type Policy struct {
	Substyle string // "" (automatic) or one of the registry's sub-styles: "framed", "plain"
}

// DefaultPolicy returns the default menu policy.
func DefaultPolicy() Policy {
	return Policy{Substyle: ""}
}

func (p Policy) Options() []catalog.OptionDefinition {
	return nil
}

func (p Policy) Fingerprint() string {
	return p.Substyle
}

func (p Policy) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"substyle": p.Substyle,
	}
}

// String returns a human-readable representation of the policy.
func (p Policy) String() string {
	return fmt.Sprintf("substyle=%s", p.Substyle)
}
