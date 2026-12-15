package gpio

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// cmdHandler is the shared CmdHandler for the "gpio" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "gpio",
	Keys: []cmdutil.KeyDef{
		{Name: "substyle", Validate: cmdutil.SubstyleValidator(gpioRegistry.Substyles())},
		{Name: "color", Validate: cmdutil.BoolValidator()},
		{Name: "font", Validate: cmdutil.FontValidator()},
		{Name: "fgcolor", Validate: cmdutil.AllowedValidator(allowedFGColors)},
	},
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "substyle":
			return p.Substyle
		case "color":
			return boolStr(p.Color)
		case "font":
			return p.Font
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
		case "substyle":
			policyState.policy.Substyle = gpioRegistry.NormalizeSubstyle(value)
		case "color":
			if v, ok := cmdutil.ParseBool(value); ok {
				policyState.policy.Color = v
			}
		case "font":
			policyState.policy.Font = value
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
		Summary:  "GPIO pin state list on the main display or compact GPIO counters on secondary displays.",
		Order:    40,
		Options: []catalog.OptionDefinition{
			{Key: "substyle", Type: "string", Summary: "Presentation; empty picks one for each region.", Default: "", Allowed: gpioRegistry.Substyles()},
			{Key: "color", Type: "bool", Summary: "Whether to color-code pin rows by level.", Default: "true", Allowed: []string{"true", "false"}},
			{Key: "font", Type: "string", Summary: "Font selection (auto or a registered font ID).", Default: "auto"},
			{Key: "fgcolor", Type: "string", Summary: "Foreground color for GPIO display elements.", Default: "cyan", Allowed: allowedFGColors},
		},
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "gpio",
		Summary: "Query or set GPIO display options.",
		Usage:   "gpio [substyle=<list|icons|detail|dashboard|activity>] [color=<true|false>] [font=<auto|font-id>] [fgcolor=<cyan|green|amber|red|white|none>]",
		Handle:  HandleCommand,
	})
}
