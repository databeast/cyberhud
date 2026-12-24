package attract_biometric

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_biometric/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_biometric",
	Title:    "Biometric",
	Summary:  "A retinal scan that fails once with NO MATCH, then confirms the identity.",
	Scene:    scene.Scene,
	Registry: registry,
})
