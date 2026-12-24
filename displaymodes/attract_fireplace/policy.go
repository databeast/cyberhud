package attract_fireplace

import (
	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/attract_fireplace/scene"
	"github.com/databeast/cyberhud/displaymodes/attract_fireplace/source"
)

// Policy is the mode's policy: its own knobs and the kit's effect switches.
type Policy = kit.PolicyOf[source.Policy]

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory. It plays continuously,
// with every kit effect off by default.
var Mode = kit.NewMode(kit.SpecOf[source.Policy]{
	ID:         "attract_fireplace",
	Title:      "Fireplace",
	Summary:    "A roaring fire that builds, burns and dies back, with curling flames and a white-hot core.",
	Scene:      scene.Scene,
	Registry:   fireplaceRegistry,
	Knobs:      source.Keys,
	Default:    source.DefaultPolicy,
	Speed:      speed,
	Continuous: true,
	Still:      scene.Still,
	Effects:    kit.NoEffects,
})

// speed is the flame speed.
func speed(p source.Policy, _ textlayout.TextHints) frameclock.Speed {
	return frameclock.Speed(p.Speed)
}

// GetPolicy returns the current fireplace policy.
func GetPolicy() Policy { return Mode.GetPolicy() }

// SetPolicy updates the fireplace policy, normalizing it first.
func SetPolicy(p Policy) { Mode.SetPolicy(p) }

// DefaultPolicy returns the default fireplace policy.
func DefaultPolicy() Policy { return Mode.DefaultPolicy() }
