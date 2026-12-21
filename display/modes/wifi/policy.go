package wifi

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/wifi/source"
)

// policy is the mode's live policy; source.Keys declares it.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    "wifi",
	Default: source.DefaultPolicy,
	Keys:    source.Keys,
})

// GetPolicy returns the current WiFi policy (thread-safe).
func GetPolicy() source.Policy { return policy.Get() }

// SetPolicy updates the WiFi policy after normalization (thread-safe). An
// fgcolor or signal_display outside its set becomes the default.
func SetPolicy(p source.Policy) { policy.Set(p) }
