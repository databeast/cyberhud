package users

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/users/source"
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
	policy.Register("Query or set users display options.")
}
