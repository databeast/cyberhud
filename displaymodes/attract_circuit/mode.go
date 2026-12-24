package attract_circuit

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_circuit/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_circuit",
	Title:    "Circuit Growth",
	Summary:  "Copper traces grow across a circuit board, branching from seed pads, then pulses of light run out along them.",
	Scene:    scene.Scene,
	Registry: registry,
})
