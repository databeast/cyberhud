package attract_cube

import (
	"github.com/databeast/cyberhud/display/modes/attract_cube/scene"
	"github.com/databeast/cyberhud/display/modes/attract_cube/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Policy is the cube's own knobs.
type Policy = source.Policy

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory. It plays continuously,
// with every kit effect off by default, so it looks as it always has. A slow
// panel shows the pose at T=0.
var Mode = kit.NewMode(kit.SpecOf[source.Policy]{
	ID:         "attract_cube",
	Title:      "Cube",
	Summary:    "A translucent cube tumbling in 3D.",
	Scene:      scene.Scene,
	Registry:   cubeRegistry,
	Knobs:      source.Keys,
	Default:    source.DefaultPolicy,
	Continuous: true,
	Effects:    kit.NoEffects,
})

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// GetPolicy returns the cube's knobs.
func GetPolicy() Policy { return Mode.GetPolicy().Knobs }

// SetPolicy replaces the cube's knobs, normalizing them first (a color that
// does not parse becomes the default), and leaves the effect switches as they
// are. It never fails; the error result is always nil and is kept for the
// snapshot tests' call sites.
func SetPolicy(p Policy) error {
	Mode.Update(func(cur *kit.PolicyOf[source.Policy]) { cur.Knobs = p })
	return nil
}

// SnapshotStyles lists the styles, for snapshot tooling.
func SnapshotStyles() []style.Style[kit.ViewOf[source.Policy]] {
	return cubeRegistry.Enumerate()
}
