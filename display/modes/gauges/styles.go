package gauges

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
)

// RegistryEnumerate exposes registered gauges styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.View] {
	return gaugesRegistry.Enumerate()
}
