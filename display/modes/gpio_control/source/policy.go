package source

// Policy holds all runtime-configurable parameters for the GPIO Control mode.
type Policy struct {
	Substyle string // "" (automatic) or one of the registry's sub-styles: "list", "compact", "grid"
}

// DefaultPolicy returns the default GPIO Control mode policy.
func DefaultPolicy() Policy {
	return Policy{}
}
