package source

// Policy captures all runtime-configurable parameters for the vumeter mode.
type Policy struct {
	Substyle string // "" (segmented LED) or one of the registry's sub-styles
}

// DefaultPolicy returns the default vumeter policy.
func DefaultPolicy() Policy {
	return Policy{}
}
