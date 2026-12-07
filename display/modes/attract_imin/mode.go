package attract_imin

import (
	"github.com/databeast/cyberhud/display/modes/attract_imin/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_imin",
	Title:    "I'm In",
	Summary:  "A wall of editor windows all typing at once, then one line left on screen.",
	Scene:    scene.Scene,
	Registry: registry,
})
