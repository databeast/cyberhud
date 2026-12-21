package source

// Policy captures all runtime-configurable parameters for the cpu mode.
type Policy struct {
	Substyle string // "" (automatic) or one of the registry's sub-styles
}

// DefaultPolicy returns the default cpu policy.
func DefaultPolicy() Policy {
	return Policy{}
}
