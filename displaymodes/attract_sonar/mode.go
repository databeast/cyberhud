package attract_sonar

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_sonar/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_sonar",
	Title:    "Sonar",
	Summary:  "A sonar scope: a sweep arm with a fading wake lights contacts as it crosses them, then a target is locked.",
	Scene:    scene.Scene,
	Registry: registry,
})
