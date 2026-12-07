package attract_hexcrack

import (
	"github.com/databeast/cyberhud/display/modes/attract_hexcrack/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_hexcrack",
	Title:    "Hex Crack",
	Summary:  "A wall of churning hex with a password brute-forced out of it, ending in ACCESS GRANTED.",
	Scene:    scene.Scene,
	Registry: registry,
})
