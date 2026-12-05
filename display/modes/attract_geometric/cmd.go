package attract_geometric

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/attract_geometric/source"
)

// cmdHandler is the declarative CmdHandler for the "attract_geometric" command verb.
var cmdHandler = &cmdutil.CmdHandler{
	Verb: "attract_geometric",
	Keys: []cmdutil.KeyDef{
		{Name: "speed", Validate: cmdutil.FloatRangeValidator(0.1, 10.0)},
		{Name: "density", Validate: cmdutil.FloatRangeValidator(0.1, 1.0)},
		{Name: "glow_intensity", Validate: cmdutil.FloatRangeValidator(0.0, 1.0)},
		{Name: "fragment_rate", Validate: cmdutil.FloatRangeValidator(0.0, 2.0)},
	},
	Get:       getPolicy,
	Apply:     applyPolicy,
	PostApply: nil,
}

// getPolicy returns the current value for a given policy key.
func getPolicy(key string) string {
	p := GetPolicy()
	switch key {
	case "speed":
		return fmt.Sprintf("%g", p.Speed)
	case "density":
		return fmt.Sprintf("%g", p.Density)
	case "glow_intensity":
		return fmt.Sprintf("%g", p.GlowIntensity)
	case "fragment_rate":
		return fmt.Sprintf("%g", p.FragmentRate)
	default:
		return ""
	}
}

// applyPolicy updates a single policy key with its validated value.
func applyPolicy(key, value string) {
	f, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return
	}
	policyState.Lock()
	defer policyState.Unlock()
	switch key {
	case "speed":
		policyState.policy.Speed = f
	case "density":
		policyState.policy.Density = f
	case "glow_intensity":
		policyState.policy.GlowIntensity = f
	case "fragment_rate":
		policyState.policy.FragmentRate = f
	}
	policyState.policy = source.NormalizePolicy(policyState.policy)
}

// HandleCommand is the catalog command handler for the "attract_geometric" verb.
func HandleCommand(args []string) string {
	return cmdHandler.Handle(args)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "attract_geometric",
		Title:    "Geometric",
		Category: "Attract",
		Summary:  "Rotating semi-transparent rectangles with sinusoidal fades and drifting pseudocode fragments.",
		Order:    200,
		Options:  source.Policy{}.Options(),
	})

	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "attract_geometric",
		Summary: "Query or set geometric display options.",
		Usage:   "attract_geometric [speed=<0.1-10.0>] [density=<0.1-1.0>] [glow_intensity=<0.0-1.0>] [fragment_rate=<0.0-2.0>]",
		Handle:  HandleCommand,
	})
}
