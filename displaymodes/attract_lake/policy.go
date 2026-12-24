package attract_lake

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_lake/scene"
	"github.com/databeast/cyberhud/displaymodes/attract_lake/source"
)

// Policy is the mode's policy: its own knobs and the kit's effect switches.
type Policy = kit.PolicyOf[source.Policy]

// stillSeconds is the moment a slow panel holds: a few drops in, with rings at
// several stages of spreading.
const stillSeconds = 5.0

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory. It plays continuously, with
// every kit effect off by default, so the rain is the whole picture.
var Mode = kit.NewMode(kit.SpecOf[source.Policy]{
	ID:         "attract_lake",
	Title:      "Lake Rain",
	Summary:    "Raindrops ripple a still lake, bending the neon sign reflections lying on its surface.",
	Scene:      scene.Scene,
	Registry:   lakeRegistry,
	Knobs:      source.Keys,
	Default:    source.DefaultPolicy,
	Continuous: true,
	Still:      stillSeconds,
	Effects:    kit.NoEffects,
})

// GetPolicy returns the current lake policy.
func GetPolicy() Policy { return Mode.GetPolicy() }

// SetPolicy updates the lake policy, normalizing it first.
func SetPolicy(p Policy) { Mode.SetPolicy(p) }

// DefaultPolicy returns the default lake policy.
func DefaultPolicy() Policy { return Mode.DefaultPolicy() }
