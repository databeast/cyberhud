package attract_neonstreet

import (
	"github.com/databeast/cyberhud/display/modes/attract_neonstreet/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_neonstreet",
	Title:    "Neon Street",
	Summary:  "Stuttering neon signs over a rain-slicked street, with reflections, ripples and a lone figure.",
	Scene:    scene.Scene,
	Registry: registry,
})
