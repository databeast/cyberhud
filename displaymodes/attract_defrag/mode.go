package attract_defrag

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_defrag/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_defrag",
	Title:    "Defrag",
	Summary:  "A disk defragmenter: fragmented blocks hop into gaps, read and write cells flashing, until the disk is packed.",
	Scene:    scene.Scene,
	Registry: registry,
})
