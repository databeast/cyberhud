package attract_frontpanel

import (
	"github.com/databeast/cyberhud/display/modes/attract_frontpanel/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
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
