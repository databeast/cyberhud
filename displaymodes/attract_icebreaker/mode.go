package attract_icebreaker

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_icebreaker/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_icebreaker",
	Title:    "ICE Breaker",
	Summary:  "A breaker program cracking layer after layer of hostile ICE until the core falls.",
	Scene:    scene.Scene,
	Registry: registry,
})
