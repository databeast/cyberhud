package source

// Policy captures all runtime-configurable parameters for the system mode.
type Policy struct {
	Substyle string // "" (automatic) or one of the registry's sub-styles
	Font     string // "auto" or a specific font ID
}

// DefaultPolicy returns the default system policy.
func DefaultPolicy() Policy {
	return Policy{
		Substyle: "",
		Font:     "auto",
	}
}
