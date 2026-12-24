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
	Summary:  "An 80s computer-graphics wireframe tunnel with glowing firewall gates.",
	Scene:    scene.Scene,
	Registry: registry,
})
