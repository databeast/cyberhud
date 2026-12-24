package attract_flythrough

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_flythrough/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_flythrough",
	Title:    "Fly-Through",
	Summary:  "A flight down a wireframe tunnel through firewall gates to a burst of light at the core.",
	Scene:    scene.Scene,
	Registry: registry,
})
