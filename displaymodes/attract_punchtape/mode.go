package attract_punchtape

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_punchtape/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_punchtape",
	Title:    "Punch Tape",
	Summary:  "Mainframe-era punched paper tape under a lit read head.",
	Scene:    scene.Scene,
	Registry: registry,
})
