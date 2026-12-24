package attract_popups

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_popups/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_popups",
	Title:    "Pop-ups",
	Summary:  "Alarm windows piling up faster than anyone could read them, then one giant ACCESS GRANTED.",
	Scene:    scene.Scene,
	Registry: registry,
})
