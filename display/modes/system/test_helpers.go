package system

func NormalizePolicy(p Policy) Policy { return normalizePolicy(p) }
func RegisteredStyleNames() []string  { return systemRegistry.RegisteredNames() }
