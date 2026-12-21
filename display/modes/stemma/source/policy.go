package source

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
