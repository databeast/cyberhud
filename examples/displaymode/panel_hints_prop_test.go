package displaymode

import (
	"testing"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"pgregory.net/rapid"
)

// An action ID the template does not advertise leaves its policy unchanged.
func TestPropertyUnadvertisedActionsChangeNothing(t *testing.T) {
	t.Cleanup(func() { SetPolicy(DefaultPolicy()) })
	rapid.Check(t, func(t *rapid.T) {
		id := action.ID(rapid.String().Filter(func(s string) bool {
			return action.ID(s) != policykit.NextStyle.ID
		}).Draw(t, "id"))
		SetPolicy(DefaultPolicy())
		before := GetPolicy()
		actor{}.Invoke(id)
		if after := GetPolicy(); after != before {
			t.Fatalf("Invoke(%q) changed the policy from %+v to %+v", id, before, after)
		}
	})
}
