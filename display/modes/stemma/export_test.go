package stemma

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

var ColorPresent = source.ColorPresent
var ColorAbsent = source.ColorAbsent

func StemmaRegistryEnumerate() []style.Style[source.Snapshot] {
	return stemmaRegistry.Enumerate()
}

func StemmaRegistryDefaultName() string {
	return style.ResolveStyle(stemmaRegistry, textlayout.TextHints{Capability: style.MonoSlow}, "stemma", "").Report.Name
}

func NewInstanceForTest(env modeapi.Env) modeapi.ModeInstance { return newInstance(env) }

// RestorePolicyForTest applies a policy snapshot through the registered
// snapshotter, as the daemon does at startup.
func RestorePolicyForTest(data map[string]interface{}) error {
	return policy.Snapshotter().RestorePolicy(data)
}
