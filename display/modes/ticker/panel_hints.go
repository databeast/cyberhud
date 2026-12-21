package ticker

import (
	"fmt"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// fitnessNotesPostApply generates notes after policy keys are applied in the
// ticker policy command. It checks if the "font_tier" or "accent" keys were
// among the applied keys and generates notes for each region the command
// applies to (ctx). With the mode running nowhere there are none. p is the
// policy after the command.
func fitnessNotesPostApply(appliedKeys []string, p Policy, ctx cmdutil.CommandContext) []string {
	fontTierChanged := false
	accentChanged := false
	for _, k := range appliedKeys {
		switch k {
		case "font_tier":
			fontTierChanged = true
		case "accent":
			accentChanged = true
		}
	}
	if !fontTierChanged && !accentChanged {
		return nil
	}

	var notes []string
	seen := map[string]bool{}
	note := func(n string) {
		if !seen[n] {
			seen[n] = true
			notes = append(notes, n)
		}
	}
	for _, hints := range ctx.Hints {
		// Font tier notes: warn when an explicit large tier is set on a small panel.
		if fontTierChanged && p.FontTier != "auto" {
			tier := source.ResolveFontTier(p, hints)
			autoTier := source.ResolveFontTier(source.Policy{FontTier: "auto"}, hints)
			if tierOrdinal(tier) > tierOrdinal(autoTier) {
				note(fmt.Sprintf(
					"note: font_tier %q is larger than auto-selected tier %q for %d×%d panel",
					p.FontTier, string(autoTier), hints.PixelWidth, hints.PixelHeight))
			}
		}

		// Accent notes: warn when accent is set on a mono panel where color has no effect.
		if accentChanged && p.Accent != "none" {
			if c := hints.Capability; c <= style.MonoFast {
				note(fmt.Sprintf("note: accent %q has no visible effect on %s panel", p.Accent, c))
			}
		}
	}
	return notes
}

// tierOrdinal returns a numeric ordering for tier comparison.
// Larger tiers return higher values.
func tierOrdinal(t tiercatalog.Tier) int {
	switch t {
	case tiercatalog.TierSmall:
		return 0
	case tiercatalog.TierNormal:
		return 1
	case tiercatalog.TierLarge:
		return 2
	case tiercatalog.TierFull:
		return 3
	default:
		return 1
	}
}
