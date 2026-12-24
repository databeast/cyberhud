package attract_terminal

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_terminal/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_terminal",
	Title:    "Terminal",
	Summary:  "A green phosphor terminal running a hacker's shell session.",
	Scene:    scene.Scene,
	Registry: registry,
})
