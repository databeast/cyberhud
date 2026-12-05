package stemma

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// cmdHandler is the shared CmdHandler for the "stemma" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb:      "stemma",
	Keys:      commandKeys(),
	PostApply: fitnessNotesPostApply,
	Get: func(key string) string {
		switch key {
		case "style":
			return GetPolicy().Style
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		switch key {
		case "style":
			policyState.policy.Style = strings.ToLower(strings.TrimSpace(value))
		}
	},
}

// commandKeys is the validated key set: style, limited to registered names.
func commandKeys() []cmdutil.KeyDef {
	return []cmdutil.KeyDef{
		{Name: "style", Validate: cmdutil.AllowedValidator(stemmaRegistry.RegisteredNames())},
	}
}

// HandleCommand is the catalog command handler for the "stemma" verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}
