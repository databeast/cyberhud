package attract_terminal

import (
	"github.com/databeast/cyberhud/display/modes/attract_terminal/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_terminal",
	Title:    "Terminal",
	Summary:  "A green phosphor shell typing out an intrusion, line by line.",
	Scene:    scene.Scene,
	Registry: registry,
})
