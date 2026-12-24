package attract_reels

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_reels/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_reels",
	Title:    "Tape Deck",
	Summary:  "A tape deck with turning reels, a counter and a dancing level meter.",
	Scene:    scene.Scene,
	Registry: registry,
})
