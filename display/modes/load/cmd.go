package load

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// cmdHandler is the CmdHandler for the "load" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "load",
	Keys: []cmdutil.KeyDef{
		{Name: "font", Validate: cmdutil.FontValidator()},
	},
	Get: func(key string) string {
		if key == "font" {
			return GetPolicy().Font
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		if key == "font" {
			policyState.policy.Font = strings.TrimSpace(value)
		}
	},
}

// HandleCommand is the catalog command handler for the "load" verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}
