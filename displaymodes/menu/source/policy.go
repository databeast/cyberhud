package source

import "fmt"

// Policy captures all runtime-configurable parameters for the menu mode.
type Policy struct {
	Substyle string // "" (the mode list) or one of the registry's sub-styles: "power", "services"
}

// DefaultPolicy returns the default menu policy.
func DefaultPolicy() Policy {
	return Policy{Substyle: ""}
}

// String returns a human-readable representation of the policy.
func (p Policy) String() string {
	return fmt.Sprintf("substyle=%s", p.Substyle)
}
