package attract_dronehud

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_dronehud/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_dronehud",
	Title:    "Drone HUD",
	Summary:  "A night-vision drone camera feed overlaid with a compass ribbon, pitch ladders and a targeting reticle.",
	Scene:    scene.Scene,
	Registry: registry,
})
