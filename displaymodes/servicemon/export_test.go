package servicemon

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// SetScript makes every frame's reading come from f, in place of the host's
// sockets, until it is called with nil.
func SetScript(f func() source.Reading) { script = f }

// RegistryStyles are the mode's styles in registration order.
func RegistryStyles() []style.Style[source.View] { return servicemonRegistry.Enumerate() }

// ResetPolicy returns the mode's policy to its default.
func ResetPolicy() { policy.Set(source.DefaultPolicy()) }

// SetPolicy replaces the mode's live policy.
func SetPolicy(p source.Policy) { policy.Set(p) }
