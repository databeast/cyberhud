package vumeter

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// RegistryEnumerate exposes registered vumeter styles for snapshot tests.
func RegistryEnumerate() []style.Style[source.Snapshot] {
	return vumeterRegistry.Enumerate()
}
