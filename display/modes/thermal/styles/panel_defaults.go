package styles

import (
	"github.com/databeast/cyberhud/display/modes/thermal/source"
)

// applyPanelDefaults sets panel-adaptive default values on the given Policy
// based on the panel's color capability and dimensions. Fields whose CLI key
// is present in the explicit map are left unchanged, allowing user-specified
// values to take precedence over automatic defaults.
//
// Panel classification rules:
//  1. Color panel with width ≥ 240 AND height ≥ 240 → detail + thermal accent
//  2. Color panel with width < 240 OR height < 240  → overview + thermal accent
//  3. Mono panel                                     → style by height + none accent
//  4. Zero dimensions (width=0 OR height=0)          → DefaultPolicy values (overview, "none" accent)
//
// The border frame is the framework's border_* keys, not part of this policy.
//
// The explicit map keys match CLI option keys: "substyle",
// "fgcolor", "show_led", "show_refresh_bar".
func applyPanelDefaults(p *source.Policy, isColor bool, width, height int, explicit map[string]bool) {
	// Determine target defaults based on panel classification.
	var targetStyle string
	var targetAccent source.FGColor

	if width == 0 || height == 0 {
		// Zero dimensions: use DefaultPolicy values.
		targetStyle = "overview"
		targetAccent = source.FGNone
	} else if isColor {
		if width >= 240 && height >= 240 {
			// Color ≥240×240: detail + thermal
			targetStyle = "detail"
			targetAccent = source.FGThermal
		} else {
			// Color <240 (either dimension): overview + thermal
			targetStyle = "overview"
			targetAccent = source.FGThermal
		}
	} else {
		// Monochrome panel: accent is always "none".
		targetAccent = source.FGNone
		if height <= 32 {
			targetStyle = "minimal"
		} else if height <= 64 {
			targetStyle = "overview"
		} else {
			targetStyle = "detail"
		}
	}

	// Apply defaults only for fields not explicitly set by the user.
	if !explicit["substyle"] {
		p.Substyle = targetStyle
	}
	if !explicit["fgcolor"] {
		p.FGColor = targetAccent
	}
}
