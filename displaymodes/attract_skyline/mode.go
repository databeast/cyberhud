package attract_skyline

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_skyline/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_skyline",
	Title:    "Skyline",
	Summary:  "A neon city skyline against a synthwave horizon.",
	Scene:    scene.Scene,
	Registry: registry,
})
