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
	Summary:  "A retro disk defragmenter: a dense grid of colored blocks above a progress bar.",
	Scene:    scene.Scene,
	Registry: registry,
})
