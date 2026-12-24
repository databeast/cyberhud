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
	Summary:  "A chaotic heap of overlapping alarm windows, in the style of a hacking-film montage.",
	Scene:    scene.Scene,
	Registry: registry,
})
