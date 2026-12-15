package source

import "github.com/databeast/cyberhud/display/catalog"

// Policy captures all runtime-configurable parameters for the Stemma mode.
type Policy struct {
	Substyle string // "" (automatic) or one of the registry's sub-styles
}

// DefaultPolicy returns the default Stemma policy.
func DefaultPolicy() Policy {
	return Policy{
		Substyle: "",
	}
}

// Options describes the policy's keys for the catalog. The substyle option's
// allowed values are filled in by the mode from its registry, which this
// package cannot see.
func (p Policy) Options() []catalog.OptionDefinition {
	return []catalog.OptionDefinition{
		{Key: "substyle", Type: "string", Summary: "Presentation; empty picks one for each region.", Default: "", Allowed: nil},
	}
}

// Fingerprint identifies the policy for the render cache key.
func (p Policy) Fingerprint() string {
	return p.Substyle
}

// ToMap is the policy in its persisted, wire-format shape.
func (p Policy) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"substyle": p.Substyle,
	}
}
