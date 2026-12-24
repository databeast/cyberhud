package attract_selfdestruct

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_selfdestruct/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_selfdestruct",
	Title:    "Self-Destruct",
	Summary:  "A self-destruct countdown: lockout, a reactor pulsing faster, the timer going red, and an abort at 00:01.",
	Scene:    scene.Scene,
	Registry: registry,
})
