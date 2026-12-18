package system

// NormalizePolicy is the policy as SetPolicy would store it.
func NormalizePolicy(p Policy) Policy { return policy.Normalize(p) }
func RegisteredStyleNames() []string  { return systemRegistry.RegisteredNames() }
