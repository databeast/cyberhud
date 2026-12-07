package attract_punchtape

import (
	"github.com/databeast/cyberhud/display/modes/attract_punchtape/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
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
