package attract_biohazard

import (
	"github.com/databeast/cyberhud/display/modes/attract_biohazard/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory.
var Mode = kit.NewMode(kit.Spec{
	ID:       "attract_biohazard",
	Title:    "Biohazard",
	Summary:  "A containment-lab monitor: heartbeat trace, creeping gauges, an alarm, then a flatline.",
	Scene:    scene.Scene,
	Registry: registry,
})
