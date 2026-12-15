package displaymode

import (
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

// Compile-time check: Handler implements action.Handler.
var _ action.Handler = Handler{}

// Policy captures the runtime-configurable parameters for the template mode.
type Policy struct {
	Substyle string // "" (automatic) or one of the registry's sub-styles
}

var _ catalog.ConfigPolicy = Policy{}

func (p Policy) Fingerprint() string           { return "template|" + p.Substyle }
func (p Policy) ToMap() map[string]interface{} { return map[string]interface{}{"substyle": p.Substyle} }
func (p Policy) Options() []catalog.OptionDefinition {
	return []catalog.OptionDefinition{substyleOption()}
}

// substyleOption is the catalog option for the sub-style key. Its allowed
// values come from the registry, so a new variant shows up without edits here.
func substyleOption() catalog.OptionDefinition {
	return catalog.OptionDefinition{Key: "substyle", Type: "string", Summary: "Presentation variant; empty picks one for each region.", Default: "", Allowed: templateRegistry.Substyles()}
}

// DefaultPolicy returns the template default policy.
func DefaultPolicy() Policy {
	return Policy{Substyle: ""}
}

// policyState holds the mutex-protected active policy.
var policyState = struct {
	sync.RWMutex
	policy Policy
}{policy: DefaultPolicy()}

// GetPolicy returns the current policy (thread-safe).
func GetPolicy() Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return policyState.policy
}

// SetPolicy updates the policy after normalization (thread-safe).
func SetPolicy(p Policy) {
	policyState.Lock()
	defer policyState.Unlock()
	policyState.policy = normalizePolicy(p)
}

// normalizePolicy holds the sub-style to one the registry has, or "" (automatic).
func normalizePolicy(p Policy) Policy {
	p.Substyle = templateRegistry.NormalizeSubstyle(p.Substyle)
	return p
}

// cmdHandler provides CLI verb processing for the displaymode template.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "displaymode",
	Keys: []cmdutil.KeyDef{
		{Name: "substyle", Validate: cmdutil.SubstyleValidator(templateRegistry.Substyles())},
	},
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "substyle":
			return p.Substyle
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		switch key {
		case "substyle":
			policyState.policy.Substyle = templateRegistry.NormalizeSubstyle(value)
		}
	},
}

// HandleCommand processes displaymode console commands.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}

// RenderCacheKey returns a change-detection string derived from the current policy.
func RenderCacheKey() string {
	p := GetPolicy()
	return "template|" + p.Substyle
}

// BuildView performs registry-based style dispatch and returns mode-internal ViewData.
func BuildView(hints textlayout.TextHints) ViewData {
	pol := GetPolicy()
	s, _ := style.ResolveStyle(templateRegistry, hints, "displaymode", pol.Substyle)
	ctx := style.NewStyleContext(hints)
	svd := s.Build(Snapshot{}, pol, ctx)
	return convertFromStyleViewData(svd)
}

// Handler implements action.Handler for the template display mode.
type Handler struct{}

// HandleAction processes logical UI inputs. Left/Right return Dirty=true.
func (Handler) HandleAction(act action.Action, cursor, itemCount int) action.Result {
	switch act {
	case action.Left, action.Right:
		return action.Result{Dirty: true}
	default:
		return action.Result{}
	}
}

func init() {
	catalog.Register(catalog.Definition{
		ID:      "displaymode",
		Title:   "Display Mode Template",
		Summary: "Skeleton template demonstrating all display mode framework patterns.",
		Order:   999,
		Options: DefaultPolicy().Options(),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "displaymode",
		Summary: "Query or set template display mode options.",
		Usage:   "displaymode [substyle=<name>]",
		Handle:  HandleCommand,
	})
}
