package stemma

import (
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

var ColorPresent = source.ColorPresent
var ColorAbsent = source.ColorAbsent

func StemmaRegistryEnumerate() []style.Style[source.Snapshot, source.Policy] {
	return stemmaRegistry.Enumerate()
}

func StemmaRegistryDefaultName() string {
	s, _ := style.ResolveStyle(stemmaRegistry, textlayout.TextHints{}, "stemma", "")
	return s.Name()
}

func NewInstanceForTest() displaymodes.ModeInstance { return newInstance() }

// RestorePolicyForTest applies a policy snapshot through the registered
// snapshotter, as the daemon does at startup.
func RestorePolicyForTest(data map[string]interface{}) error {
	return stemmaSnapshotter{}.RestorePolicy(data)
}
