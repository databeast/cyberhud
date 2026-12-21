package displaymode

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Compile-time check: actor implements modeapi.Actor.
var _ modeapi.Actor = actor{}

// Policy captures the runtime-configurable parameters for the template mode.
type Policy struct {
	Substyle string // "" (automatic) or one of the registry's sub-styles
}

// DefaultPolicy returns the template default policy.
func DefaultPolicy() Policy {
	return Policy{Substyle: ""}
}

// policy is the mode's live policy, declared once: policykit derives the
// console command, usage line, catalog options, saved-policy map, restore and
// fingerprint from Keys. The sub-style's values come from the registry, so a
// new variant shows up without edits here.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "displaymode",
	Default: DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(templateRegistry.Substyles(), templateRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation variant; empty picks one for each region."),
	},
})

// GetPolicy returns the current policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }

// BuildView performs registry-based style dispatch and returns mode-internal
// ViewData. The mode resolves the policy into the snapshot (the template's is
// empty); the style sees only the snapshot.
func BuildView(hints textlayout.TextHints) ViewData {
	res := style.ResolveStyle(templateRegistry, hints, "displaymode", GetPolicy().Substyle)
	return convertFromStyleViewData(res.Finish(res.Style.Build(Snapshot{}, res.Context(hints))))
}

// actions are the template's advertised actions, in priority order: position
// 0 is the primary action. A mode with a substyle key puts NextStyle first.
// The list is fixed, and its IDs and order are a published contract that
// users' saved bindings rely on. The mode knows nothing about what invokes
// an action.
var actions = []action.Def{policykit.NextStyle}

// actor is the template's modeapi.Actor. A real mode implements Invoke on its
// instance, where its state (a cursor, a selection) lives.
type actor struct{}

// Invoke is called only with an ID from actions. The mode decides what the
// action means in its current state.
func (actor) Invoke(id action.ID) {
	if id == policykit.NextStyle.ID {
		policy.NextSubstyle()
	}
}

func init() {
	catalog.Register(catalog.Definition{
		ID:      "displaymode",
		Title:   "Display Mode Template",
		Summary: "Skeleton template demonstrating all display mode framework patterns.",
		Order:   999,
		Options: policy.Options(),
		Actions: actions,
	})
	policy.Register("Query or set template display mode options.")
}
