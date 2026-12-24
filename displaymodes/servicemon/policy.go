package servicemon

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// policy is the mode's live policy; source.Keys declares it. policykit
// derives the console command, the catalog options and policy persistence
// from it.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    modeID,
	Default: source.DefaultPolicy,
	Keys:    source.Keys,
})

func init() {
	policy.Register("Query or set servicemon display options.")
}
