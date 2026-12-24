package attract_dialup

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_dialup/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_dialup",
	Title:    "Dial-Up",
	Summary:  "90s dial-up modem: a scrolling audio spectrogram above a terse connection log.",
	Scene:    scene.Scene,
	Registry: registry,
})
