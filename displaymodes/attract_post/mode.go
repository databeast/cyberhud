package attract_post

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_post/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_post",
	Title:    "Boot POST",
	Summary:  "A retro BIOS power-on screen: dense monospaced firmware text from the era of beige PCs.",
	Scene:    scene.Scene,
	Registry: registry,
})
