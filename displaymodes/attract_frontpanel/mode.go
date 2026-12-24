package attract_frontpanel

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_frontpanel/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_frontpanel",
	Title:    "Front Panel",
	Summary:  "A mainframe operator console of counting LEDs and flipping switches that ends in HALT.",
	Scene:    scene.Scene,
	Registry: registry,
})
