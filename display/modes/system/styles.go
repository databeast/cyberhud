package system

import (
	"github.com/databeast/cyberhud/display/modes/system/source"
	"github.com/databeast/cyberhud/display/style"
)

// Allowed style variant tokens for the system mode. The full style name is
// <capability-prefix>-<WxH>[-<variant>]; these are the variant suffixes.
const (
	StyleDefault = "default"
	StyleCompact = "compact"
)

// SystemRegistryEnumerate exposes registered system styles for snapshot tests.
func SystemRegistryEnumerate() []style.Style[source.SystemSnapshot] {
	return systemRegistry.Enumerate()
}
