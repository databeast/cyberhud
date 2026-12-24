package cpu

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/cpu/source"
)

// RegistryEnumerate exposes registered cpu styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.Snapshot] {
	return cpuRegistry.Enumerate()
}
