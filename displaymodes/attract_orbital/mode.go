package attract_orbital

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_orbital/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_orbital",
	Title:    "Orbital",
	Summary:  "A satellite's ground track across a dotted world map, then a pass over a ground station and a lock.",
	Scene:    scene.Scene,
	Registry: registry,
})
