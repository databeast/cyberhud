package qrcode

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
)

// policy is the mode's live policy; source.Keys declares it. The code list is
// edited by the add, remove and clear sub-commands, added in init.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    "qrcode",
	Default: source.DefaultPolicy,
	Keys:    source.Keys,
	Usage: "qrcode [dwell_ms=<2000-600000>] [ec_level=<low|medium|quartile|high>] | " +
		"qrcode add <kind> label=<text> [field=value ...] | qrcode remove <number|label> | " +
		"qrcode clear | qrcode list | qrcode kinds",
})

// GetPolicy returns a copy of the active policy.
func GetPolicy() source.Policy { return clonePolicy(policy.Get()) }

// SetPolicy replaces the active policy after normalizing it.
func SetPolicy(p source.Policy) { policy.Set(clonePolicy(p)) }

// updatePolicy applies edit to a copy of the active policy under the lock,
// then normalizes the result.
func updatePolicy(edit func(*source.Policy)) {
	policy.Update(func(p *source.Policy) {
		*p = clonePolicy(*p)
		edit(p)
	})
}

// clonePolicy copies the code list, so a caller editing its copy cannot touch
// the active policy.
func clonePolicy(p source.Policy) source.Policy {
	codes := make([]source.Code, len(p.Codes))
	for i, c := range p.Codes {
		fields := make(map[string]string, len(c.Fields))
		for k, v := range c.Fields {
			fields[k] = v
		}
		codes[i] = source.Code{Label: c.Label, Kind: c.Kind, Fields: fields}
	}
	p.Codes = codes
	return p
}
