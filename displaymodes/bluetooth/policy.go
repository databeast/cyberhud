package bluetooth

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// policy is the mode's live policy. It has no keys of its own; declaring it
// gives the mode its console command and policy persistence, which carry the
// mode-universal decoration keys.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    modeID,
	Default: source.DefaultPolicy,
})

func init() {
	policy.Register("Query or set bluetooth display options.")
}
