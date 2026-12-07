package source

import "github.com/databeast/cyberhud/display/catalog"

// Policy captures all runtime-configurable parameters for the Stemma mode.
type Policy struct {
	Style string // registered style name; empty uses automatic resolution
}

// DefaultPolicy returns the default Stemma policy.
func DefaultPolicy() Policy {
	return Policy{
		Style: "",
	}
}

// Options describes the policy's keys for the catalog. The style option's
// allowed values are filled in by the mode from its registry, which this
// package cannot see.
func (p Policy) Options() []catalog.OptionDefinition {
	return []catalog.OptionDefinition{
		{Key: "style", Type: "string", Summary: "Visual presentation style.", Default: "", Allowed: nil},
	}
}

// Fingerprint identifies the policy for the render cache key.
func (p Policy) Fingerprint() string {
	return p.Style
}

// ToMap is the policy in its persisted, wire-format shape.
func (p Policy) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"style": p.Style,
	}
}
