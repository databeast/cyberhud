package displaymodes

// IsKnown reports whether a mode id is registered in the instance-based registry.
func IsKnown(mode string) bool {
	return IsKnownInstance(mode)
}
