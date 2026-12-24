package gauges

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/gauges/source"
)

// RegistryEnumerate exposes registered gauges styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.View] {
	return gaugesRegistry.Enumerate()
}
