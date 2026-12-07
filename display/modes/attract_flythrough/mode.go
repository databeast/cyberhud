package attract_flythrough

import (
	"github.com/databeast/cyberhud/display/modes/attract_flythrough/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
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
