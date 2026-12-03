package systemd

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
)

// cmdHandler is the shared CmdHandler for the "systemd" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb:      "systemd",
	Keys:      commandKeys(),
	PostApply: fitnessNotesPostApply,
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "style":
			return p.Style
		case "color_accent":
			return p.ColorAccent
		}
		if k, ok := source.LookupEffect(key); ok {
			if k.Get(p.Effects) {
				return "true"
			}
			return "false"
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		switch key {
		case "style":
			policyState.policy.Style = strings.ToLower(strings.TrimSpace(value))
			return
		case "color_accent":
			policyState.policy.ColorAccent = strings.ToLower(strings.TrimSpace(value))
			return
		}
		if k, ok := source.LookupEffect(key); ok {
			if on, ok := cmdutil.ParseBool(value); ok {
				k.Set(&policyState.policy.Effects, on)
			}
		}
	},
}

// commandKeys is the validated key set: style, accent, and one bool per effect
// switch in source.EffectKeys.
func commandKeys() []cmdutil.KeyDef {
	keys := []cmdutil.KeyDef{
		{Name: "style", Validate: cmdutil.AllowedValidator(systemdRegistry.RegisteredNames())},
		{Name: "color_accent", Validate: cmdutil.AllowedValidator(source.AllowedAccents)},
	}
	for _, k := range source.EffectKeys {
		keys = append(keys, cmdutil.KeyDef{Name: k.Key(), Validate: cmdutil.BoolValidator()})
	}
	return keys
}

// commandUsage is the usage line, generated from the same key set.
func commandUsage() string {
	var b strings.Builder
	b.WriteString("systemd [style=<name>] [color_accent=<cyan|green|amber|red|white|none>]")
	for _, k := range source.EffectKeys {
		b.WriteString(" [" + k.Key() + "=<true|false>]")
	}
	return b.String()
}

// HandleCommand is the catalog command handler for the "systemd" verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}
