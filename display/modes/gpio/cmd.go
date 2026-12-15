package gpio

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/gpio/source"
)

// cmdHandler is the shared CmdHandler for the "gpio" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "gpio",
	Keys: []cmdutil.KeyDef{
		{Name: "color", Validate: cmdutil.BoolValidator()},
		{Name: "fgcolor", Validate: cmdutil.AllowedValidator(allowedFGColors)},
	},
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "color":
			return boolStr(p.Color)
		case "fgcolor":
			return p.FGColor
		default:
			return ""
		}
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		switch key {
		case "color":
			if v, ok := cmdutil.ParseBool(value); ok {
				policyState.policy.Color = v
			}
		case "fgcolor":
			policyState.policy.FGColor = strings.ToLower(strings.TrimSpace(value))
		}
	},
}

// HandleCommand is the catalog command handler for the "gpio" verb.
// It delegates to cmdHandler for per-key validation, atomic policy mutation,
// and formatted query responses.
//
// Framework pattern demonstrated: Command handling via cmdutil.CmdHandler
// with per-key validators.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "gpio",
		Title:    "GPIO",
		Category: "System",
		Scope:    "any",
		Summary:  "What the GPIO header is doing: driven and read pins with their levels, and which buses are up.",
		Order:    40,
		Options:  source.DefaultPolicy().Options(),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "gpio",
		Summary: "Query or set GPIO display options.",
		Usage:   "gpio [color=<true|false>] [fgcolor=<cyan|green|amber|red|white|none>]",
		Handle:  HandleCommand,
	})
}
