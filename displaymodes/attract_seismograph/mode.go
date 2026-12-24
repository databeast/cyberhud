package attract_seismograph

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_seismograph/scene"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_seismograph",
	Title:    "Seismograph",
	Summary:  "A seismograph paper strip: a quiet trace, a P-wave tremor, then the S-wave hits and the magnitude settles.",
	Scene:    scene.Scene,
	Registry: registry,
})
