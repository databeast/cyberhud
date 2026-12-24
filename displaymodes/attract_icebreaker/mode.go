package attract_icebreaker

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_icebreaker/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_icebreaker",
	Title:    "ICE Breaker",
	Summary:  "Cyberpunk netrunning: layered hostile ICE barriers and the breaker program working through them.",
	Scene:    scene.Scene,
	Registry: registry,
})
