package stemma

import (
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// cmdHandler is the shared CmdHandler for the "stemma" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "stemma",
	Keys: commandKeys(),
	Get: func(key string) string {
		switch key {
		case "substyle":
			return GetPolicy().Substyle
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		switch key {
		case "substyle":
			policyState.policy.Substyle = stemmaRegistry.NormalizeSubstyle(value)
		}
	},
}

// commandKeys is the validated key set: substyle, limited to the registry's
// sub-styles.
func commandKeys() []cmdutil.KeyDef {
	return []cmdutil.KeyDef{
		{Name: "substyle", Validate: cmdutil.SubstyleValidator(stemmaRegistry.Substyles())},
	}
}

// HandleCommand is the catalog command handler for the "stemma" verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}
