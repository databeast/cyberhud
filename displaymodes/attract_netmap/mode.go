package attract_netmap

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_netmap/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_netmap",
	Title:    "Net Map",
	Summary:  "A hacker-film network topology map of glowing nodes and links.",
	Scene:    scene.Scene,
	Registry: registry,
})
