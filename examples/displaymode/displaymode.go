package displaymode

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Compile-time check: Handler implements modeapi.Handler.
var _ modeapi.Handler = Handler{}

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

// Handler implements modeapi.Handler for the template display mode.
type Handler struct{}

// HandleAction processes logical UI inputs. Left/Right return Dirty=true.
func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	switch act {
	case modeapi.Left, modeapi.Right:
		return modeapi.Result{Dirty: true}
	default:
		return modeapi.Result{}
	}
}

func init() {
	catalog.Register(catalog.Definition{
		ID:      "displaymode",
		Title:   "Display Mode Template",
		Summary: "Skeleton template demonstrating all display mode framework patterns.",
		Order:   999,
		Options: policy.Options(),
	})
	policy.Register("Query or set template display mode options.")
}
