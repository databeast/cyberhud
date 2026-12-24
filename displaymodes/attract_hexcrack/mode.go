package attract_hexcrack

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_hexcrack/scene"
	"github.com/databeast/cyberhud/displaymodes/attract_hexcrack/source"
)

// Policy is the mode's policy: its own knobs and the kit's dwell and effect
// switches.
type Policy = kit.PolicyOf[source.Policy]

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.SpecOf[source.Policy]{
	ID:       "attract_hexcrack",
	Title:    "Hex Crack",
	Summary:  "A wall of churning hex with a password brute-forced out of it, ending in ACCESS GRANTED.",
	Scene:    scene.Scene,
	Registry: registry,
	Knobs:    source.Keys,
	Default:  source.DefaultPolicy,
})
