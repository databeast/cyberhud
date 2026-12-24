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
	Summary:  "A paper tape feeding past a lit read head while the message it encodes types out.",
	Scene:    scene.Scene,
	Registry: registry,
})
