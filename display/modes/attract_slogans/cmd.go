package attract_slogans

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
)

// cmdHandler is the shared CmdHandler for the mode's command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb:      modeID,
	Keys:      commandKeys(),
	PostApply: fitnessNotesPostApply,
	Get: func(key string) string {
		p := GetPolicy()
		switch key {
		case "style":
			if p.Style == "" {
				return source.AutoStyle
			}
			return p.Style
		case "palette":
			return p.Palette
		case "order":
			return p.Order
		case "dwell":
			return strconv.Itoa(p.Dwell)
		}
		if k, ok := source.LookupEffect(key); ok {
			return strconv.FormatBool(k.Get(p.Effects))
		}
		return ""
	},
	Apply: func(key, value string) {
		policyState.Lock()
		defer policyState.Unlock()
		v := strings.ToLower(strings.TrimSpace(value))
		switch key {
		case "style":
			if v == source.AutoStyle {
				v = ""
			}
			policyState.policy.Style = v
			return
		case "palette":
			policyState.policy.Palette = v
			return
		case "order":
			policyState.policy.Order = v
			return
		case "dwell":
			if n, err := strconv.Atoi(v); err == nil {
				policyState.policy.Dwell = clampDwell(n)
			}
			return
		}
		if k, ok := source.LookupEffect(key); ok {
			if on, ok := cmdutil.ParseBool(v); ok {
				k.Set(&policyState.policy.Effects, on)
			}
		}
	},
}

// commandKeys is the validated key set: style, palette, order, dwell, and one
// bool per effect switch in source.EffectKeys.
func commandKeys() []cmdutil.KeyDef {
	keys := []cmdutil.KeyDef{
		{Name: "style", Validate: cmdutil.AllowedValidator(styleValues())},
		{Name: "palette", Validate: cmdutil.AllowedValidator(source.AllowedPalettes)},
		{Name: "order", Validate: cmdutil.AllowedValidator(source.AllowedOrders)},
		{Name: "dwell", Validate: dwellValidator},
	}
	for _, k := range source.EffectKeys {
		keys = append(keys, cmdutil.KeyDef{Name: k.Key(), Validate: cmdutil.BoolValidator()})
	}
	return keys
}

// dwellValidator accepts whole seconds from MinDwell to MaxDwell.
func dwellValidator(value string) string {
	if reason := cmdutil.IntValidator(source.MinDwell)(value); reason != "" {
		return reason
	}
	if n, _ := strconv.Atoi(strings.TrimSpace(value)); n > source.MaxDwell {
		return fmt.Sprintf("must be <= %d", source.MaxDwell)
	}
	return ""
}

// commandUsage is the usage line, generated from the same key set.
func commandUsage() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s [style=<auto|name>] [palette=<%s>] [order=<%s>] [dwell=<%d-%d>]",
		modeID, strings.Join(source.AllowedPalettes, "|"), strings.Join(source.AllowedOrders, "|"),
		source.MinDwell, source.MaxDwell)
	for _, k := range source.EffectKeys {
		b.WriteString(" [" + k.Key() + "=<true|false>]")
	}
	return b.String()
}

// HandleCommand is the catalog command handler for the mode's verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}
