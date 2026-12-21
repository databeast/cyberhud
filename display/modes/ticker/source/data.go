package source

import (
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
)

// TickerSnapshot captures the current ticker state. ViewOf formats it into the
// View the styles place.
type TickerSnapshot struct {
	Directives   []LineDirective      // Current feed directives.
	Policy       Policy               // Current ticker policy.
	ScrollOffset int                  // Vertical scroll offset (line index).
	StripSprites []widgets.Sprite     // Pre-rendered sprites from active strips; nil if inactive.
	Hints        textlayout.TextHints // TextHints for catalog-validated font resolution.
}

// AllEmptyItems returns true if items is nil, empty, or contains only empty strings.
func AllEmptyItems(items []string) bool {
	if len(items) == 0 {
		return true
	}
	for _, item := range items {
		if item != "" {
			return false
		}
	}
	return true
}
