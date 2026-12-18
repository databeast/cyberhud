package attract_matrix

import (
	"github.com/databeast/cyberhud/display/modes/attract_matrix/scene"
	"github.com/databeast/cyberhud/display/modes/attract_matrix/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Policy is the rain's own knobs.
type Policy = source.Policy

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory. It plays continuously,
// with every kit effect off by default, so it looks as it always has. A slow
// panel shows the rain at the start of its cycle, frozen.
var Mode = kit.NewMode(kit.SpecOf[source.Policy]{
	ID:         "attract_matrix",
	Title:      "Matrix",
	Summary:    "Animated matrix digital rain effect with scrolling columns of pseudorandom glyphs.",
	Scene:      scene.Scene,
	Registry:   matrixRegistry,
	Knobs:      source.Keys,
	Default:    source.DefaultPolicy,
	Normalize:  source.RepairSpeeds,
	Continuous: true,
	Effects:    kit.NoEffects,
})

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// GetPolicy returns the rain's knobs.
func GetPolicy() Policy { return Mode.GetPolicy().Knobs }

// SetPolicy replaces the rain's knobs, normalizing them first, and leaves the
// effect switches as they are.
func SetPolicy(p Policy) {
	Mode.Update(func(cur *kit.PolicyOf[source.Policy]) { cur.Knobs = p })
}

// SnapshotStyles lists the styles, for snapshot tooling.
func SnapshotStyles() []style.Style[kit.ViewOf[source.Policy]] {
	return matrixRegistry.Enumerate()
}

// ResetDerivedCaches clears the font cache, which is derived from panel hints
// and shared across instances.
func ResetDerivedCaches() { source.ResetFontCache() }
