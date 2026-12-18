package displaymode

import (
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
	"pgregory.net/rapid"
)

// For any modeapi.Action value not equal to modeapi.Left or modeapi.Right,
// Handler{}.HandleAction(act) shall return a zero-value modeapi.Result{}.
func TestPropertyUnhandledActionsReturnZeroResult(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		act := modeapi.Action(rapid.Uint8().Filter(func(a uint8) bool {
			return modeapi.Action(a) != modeapi.Left && modeapi.Action(a) != modeapi.Right
		}).Draw(t, "action"))

		if result := (Handler{}).HandleAction(act); result != (modeapi.Result{}) {
			t.Fatalf("action %d returned non-zero result: %+v", act, result)
		}
	})
}
