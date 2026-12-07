package load

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// cmdHandler is the CmdHandler for the "load" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "load",
	Keys: []cmdutil.KeyDef{
		{Name: "style", Validate: cmdutil.AllowedValidator(loadRegistry.RegisteredNames())},
		{Name: "font", Validate: cmdutil.FontValidator()},
	},
	PostApply: fitnessNotesPostApply,
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "style":
			return p.Style
		case "font":
			return p.Font
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		switch key {
		case "style":
			policyState.policy.Style = strings.ToLower(strings.TrimSpace(value))
		case "font":
			policyState.policy.Font = strings.TrimSpace(value)
		}
	},
}

// HandleCommand is the catalog command handler for the "load" verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}
