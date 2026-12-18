package load

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
)

// RegistryEnumerate exposes registered load styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.Snapshot] {
	return loadRegistry.Enumerate()
}
