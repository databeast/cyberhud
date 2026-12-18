package attract_popsquares

import (
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modes/attract_popsquares/scene"
	"github.com/databeast/cyberhud/display/modes/attract_popsquares/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Policy is the mode's policy: its own knobs and the kit's effect switches.
type Policy = kit.PolicyOf[source.Policy]

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory. It plays continuously,
// with every kit effect off by default, so it looks as it always has.
var Mode = kit.NewMode(kit.SpecOf[source.Policy]{
	ID:         "attract_popsquares",
	Title:      "Pop Squares",
	Summary:    "A calm grid of color cells that gently pulse and fade — a supercomputer idling.",
	Scene:      scene.Scene,
	Registry:   popsquaresRegistry,
	Knobs:      source.Keys,
	Default:    source.DefaultPolicy,
	Speed:      speed,
	Continuous: true,
	Still:      scene.Still,
	Effects:    kit.NoEffects,
})

// speed is the animation rate; a panel of a few pixels runs it a little
// slower, to stay calm.
func speed(p source.Policy, h textlayout.TextHints) frameclock.Speed {
	if max(h.PixelWidth, h.PixelHeight) <= 16 && min(h.PixelWidth, h.PixelHeight) <= 8 {
		return frameclock.Speed(min(p.Speed, 0.8))
	}
	return frameclock.Speed(p.Speed)
}

// GetPolicy returns the current popsquares policy.
func GetPolicy() Policy { return Mode.GetPolicy() }

// SetPolicy updates the popsquares policy, normalizing it first.
func SetPolicy(p Policy) { Mode.SetPolicy(p) }

// DefaultPolicy returns the default popsquares policy.
func DefaultPolicy() Policy { return Mode.DefaultPolicy() }
