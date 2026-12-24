package menu

import (
	displaymodes "github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/highlight"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    "menu",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[source.Policy]{
		policykit.Field("substyle", policykit.Substyle(menuRegistry.Substyles(), menuRegistry.NormalizeSubstyle),
			func(p *source.Policy) *string { return &p.Substyle }, "Page: empty for the mode list, power for the power actions, services for the loaded systemd services."),
	},
})

// highlightDefault is the menu's selection effects: the label decrypts as the
// selection lands on it, then breathes while it rests.
var highlightDefault = decorations.Static(decorations.Values{
	highlight.KeySelect: string(highlight.SelectDecrypt),
	highlight.KeyIdle:   string(highlight.IdlePulse),
})

func init() {
	policy.Register("Query or set menu display options.")
	highlight.Decoration.RegisterModeDefault(displaymodes.Menu, highlightDefault)
}
