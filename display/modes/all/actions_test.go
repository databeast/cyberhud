package all

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/golden"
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

// TestModeActionContract pins every mode's action IDs, in order. Saved
// bindings name them (<mode>:<action>, modeAction[N]), so a rename, reorder
// or removal breaks users' configs; this fails until the golden file is
// regenerated on purpose with CYBERHUD_UPDATE_GOLDEN=1 (Req 2.2, 2.3).
func TestModeActionContract(t *testing.T) {
	var b strings.Builder
	for _, d := range catalog.Definitions() {
		if len(d.Actions) == 0 {
			continue
		}
		ids := make([]string, len(d.Actions))
		for i, a := range d.Actions {
			ids[i] = string(a.ID)
		}
		fmt.Fprintf(&b, "%s: %s\n", d.ID, strings.Join(ids, " "))
	}
	golden.Assert(t, "testdata/actions.golden", []byte(b.String()))
}
