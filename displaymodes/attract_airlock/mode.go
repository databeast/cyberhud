package attract_airlock

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_airlock/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_airlock",
	Title:    "Airlock",
	Summary:  "A sci-fi airlock: hazard-striped doors, pressure readouts and the stars beyond.",
	Scene:    scene.Scene,
	Registry: registry,
})
