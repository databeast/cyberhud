package attract_skyline

import (
	"github.com/databeast/cyberhud/display/modes/attract_skyline/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_skyline",
	Title:    "Skyline",
	Summary:  "A neon city against a synthwave horizon, with a link resolving overhead.",
	Scene:    scene.Scene,
	Registry: registry,
})
