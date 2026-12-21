package all

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// TestEveryModeWithActionsIsAnActor is the gate between a mode's advertised
// actions and its handling of them: a mode that lists actions implements
// modeapi.Actor, and a mode that implements it lists some.
func TestEveryModeWithActionsIsAnActor(t *testing.T) {
	env := modeapi.Env{
		Region: "main",
		Hints:  textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240)),
		Clock:  frameclock.New(),
	}
	for _, d := range catalog.Definitions() {
		inst, ok := displaymodes.GetInstance(d.ID, env)
		if !ok {
			continue // a catalog entry with no factory
		}
		_, actor := inst.(modeapi.Actor)
		switch {
		case len(d.Actions) > 0 && !actor:
			t.Errorf("mode %s advertises %d actions but does not implement modeapi.Actor", d.ID, len(d.Actions))
		case len(d.Actions) == 0 && actor:
			t.Errorf("mode %s implements modeapi.Actor but advertises no actions", d.ID)
		}
	}
}
