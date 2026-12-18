package cpu

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
)

// RegistryEnumerate exposes registered cpu styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.Snapshot] {
	return cpuRegistry.Enumerate()
}
