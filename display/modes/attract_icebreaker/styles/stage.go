package styles

import (
	"github.com/databeast/cyberhud/display/modes/attract_icebreaker/scene"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// stageBuild is the engine every style of the mode drives. It draws the scene
// at the frame's moment at the panel's size and runs the frame's effects over
// it (see kit.Stage). Every animated value arrives resolved in the frame; this
// only places and draws.
func stageBuild(snap kit.Snapshot, pol kit.Policy, ctx style.StyleContext, _ kit.Params) style.ViewData {
	return kit.Stage(scene.Scene, snap.Frame, ctx, pol.Effects)
}
