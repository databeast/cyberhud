package pager

import (
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/pager/source"
)

type Policy = source.Policy

func DefaultPolicy() source.Policy { return source.DefaultPolicy() }

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys are assembled
// here. Every console key is applied with State.Update, so a change cannot
// lose a concurrent one (the old handler read, edited and wrote the policy
// in three steps).
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:      "pager",
	Default:   source.DefaultPolicy,
	Keys:      policyKeys(),
	PostApply: sourceChangePostApply,
})

// policyKeys is the key list in console order: source.SourceKeys, the
// substyle, then source.AfterSubstyleKeys.
func policyKeys() []policykit.Key[Policy] {
	keys := append([]policykit.Key[Policy](nil), source.SourceKeys...)
	keys = append(keys, policykit.Field("substyle", policykit.Substyle(pagerRegistry.Substyles(), pagerRegistry.NormalizeSubstyle),
		func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."))
	return append(keys, source.AfterSubstyleKeys...)
}

func init() {
	policy.Register("Query or set pager display mode options.")
}

// GetPolicy returns the current pager policy (thread-safe).
func GetPolicy() source.Policy { return policy.Get() }

// SetPolicy updates the pager policy after normalization (thread-safe).
func SetPolicy(p source.Policy) { policy.Set(p) }

// sourceChangePostApply restarts the reader when the source changed and
// retunes the live scroll when its speed changed. p is the policy after the
// command.
func sourceChangePostApply(appliedKeys []string, p Policy, _ cmdutil.CommandContext) []string {
	sourceChanged := false
	scrollSpeedChanged := false
	for _, k := range appliedKeys {
		switch k {
		case "source":
			sourceChanged = true
		case "scroll_speed":
			scrollSpeedChanged = true
		}
	}

	if scrollSpeedChanged {
		_, _, scroll, _ := source.ActiveStateSnapshot()
		if scroll != nil {
			scroll.SetBaseSpeed(p.ScrollSpeed)
		}
	}

	if sourceChanged {
		source.RestartActiveReader(p)
	}
	return nil
}
