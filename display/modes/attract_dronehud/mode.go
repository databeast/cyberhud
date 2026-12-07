package attract_dronehud

import (
	"github.com/databeast/cyberhud/display/modes/attract_dronehud/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_dronehud",
	Title:    "Drone HUD",
	Summary:  "A night-vision drone view with a compass ribbon, ladders and a reticle locking onto a target.",
	Scene:    scene.Scene,
	Registry: registry,
})
