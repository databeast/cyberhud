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
	Summary:  "A modem handshake: dial tones, the screech on a scrolling spectrogram, and a stage log that ends in CONNECTED.",
	Scene:    scene.Scene,
	Registry: registry,
})
