package thermal

// allowedStyleNames returns the list of registered style names for use in validators.
func allowedStyleNames() []string { return thermalRegistry.RegisteredNames() }
