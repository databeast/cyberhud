package attract_selfdestruct

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_selfdestruct/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_selfdestruct",
	Title:    "Self-Destruct",
	Summary:  "A red-alert sci-fi self-destruct console: a pulsing reactor and a big digital timer.",
	Scene:    scene.Scene,
	Registry: registry,
})
