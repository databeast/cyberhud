package attract_starfield

import (
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modes/attract_starfield/scene"
	"github.com/databeast/cyberhud/display/modes/attract_starfield/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Policy is the mode's policy: its own knobs and the kit's effect switches.
type Policy = kit.PolicyOf[source.Policy]

// Mode is the registered mode. Importing the package registers it with the
// catalog, the command table and the mode factory. It plays continuously,
// with every kit effect off by default, so it looks as it always has. A slow
// panel shows the field at T=0.
var Mode = kit.NewMode(kit.SpecOf[source.Policy]{
	ID:         "attract_starfield",
	Title:      "Starfield",
	Summary:    "Perspective depth starfield effect with stars emanating from a central vanishing point.",
	Scene:      scene.Scene,
	Registry:   starfieldRegistry,
	Knobs:      source.Keys,
	Default:    source.DefaultPolicy,
	Speed:      speed,
	Continuous: true,
	Effects:    kit.NoEffects,
})

// speed is the travel speed; a panel of a few pixels runs it a little slower.
func speed(p source.Policy, h textlayout.TextHints) frameclock.Speed {
	if max(h.PixelWidth, h.PixelHeight) <= 16 && min(h.PixelWidth, h.PixelHeight) <= 8 {
		return frameclock.Speed(min(p.Speed, 0.9))
	}
	return frameclock.Speed(p.Speed)
}

// GetPolicy returns the current starfield policy.
func GetPolicy() Policy { return Mode.GetPolicy() }

// SetPolicy updates the starfield policy, normalizing it first.
func SetPolicy(p Policy) { Mode.SetPolicy(p) }

// DefaultPolicy returns the default starfield policy.
func DefaultPolicy() Policy { return Mode.DefaultPolicy() }

// SnapshotStyles lists the styles, for snapshot tooling.
func SnapshotStyles() []style.Style[kit.ViewOf[source.Policy]] { return starfieldRegistry.Enumerate() }
