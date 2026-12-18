package system_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/system"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestSnapshotsPNG renders every system style with its sub-style pinned.
func TestSnapshotsPNG(t *testing.T) {
	snapshot.Run(t, snapshot.Mode{
		ID:     "system",
		Styles: snapshot.FromStyles(system.SystemRegistryEnumerate()),
		Reset:  func() { system.SetPolicy(system.DefaultPolicy()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() { system.SetPolicy(system.Policy{Substyle: s.Substyle, Font: "auto"}) }
		},
	})
}

// TestSystemSubstylePins guards the snapshot test above: pinning a style's
// sub-style on its own panel must draw that style.
func TestSystemSubstylePins(t *testing.T) {
	t.Cleanup(func() { system.SetPolicy(system.DefaultPolicy()) })
	snapshot.AssertPins(t, snapshot.FromStyles(system.SystemRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		system.SetPolicy(system.Policy{Substyle: sub, Font: "auto"})
		return system.BuildView(h, nil).StyleReport.Name
	})
}
