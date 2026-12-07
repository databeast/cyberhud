package attract_netmap

import (
	"github.com/databeast/cyberhud/display/modes/attract_netmap/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_netmap",
	Title:    "Net Map",
	Summary:  "A network of nodes with a route traced hop by hop and the target going critical.",
	Scene:    scene.Scene,
	Registry: registry,
})
