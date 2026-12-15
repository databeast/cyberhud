package system

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// cmdHandler is the CmdHandler for the "system" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "system",
	Keys: []cmdutil.KeyDef{
		{Name: "substyle", Validate: cmdutil.SubstyleValidator(systemRegistry.Substyles())},
		{Name: "font", Validate: cmdutil.FontValidator()},
	},
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "substyle":
			return p.Substyle
		case "font":
			return p.Font
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		switch key {
		case "substyle":
			policyState.policy.Substyle = systemRegistry.NormalizeSubstyle(value)
		case "font":
			policyState.policy.Font = strings.TrimSpace(value)
		}
	},
}

// HandleCommand is the catalog command handler for the "system" verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}
