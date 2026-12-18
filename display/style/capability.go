package style

import (
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// Capability encodes a panel's hardware capability level as a single ordered
// value. It is panelcap.Capability; see that package for the ordering and the
// predicates.
type Capability = panelcap.Capability

const (
	MonoSlow      = panelcap.MonoSlow      // 1-bit, slow refresh (e-paper mono)
	MonoFast      = panelcap.MonoFast      // 1-bit, fast refresh (OLED mono)
	GrayscaleSlow = panelcap.GrayscaleSlow // multi-level luminance, slow refresh (grayscale e-paper)
	GrayscaleFast = panelcap.GrayscaleFast // multi-level luminance, fast refresh (grayscale LED matrix)
	ColorSlow     = panelcap.ColorSlow     // RGB, slow refresh (color e-paper)
	ColorFast     = panelcap.ColorFast     // RGB, fast refresh (color TFT)
)

// ParseCapability parses a kebab-case capability string into its Capability constant.
// Returns (MonoSlow, error) for unrecognized values.
func ParseCapability(s string) (Capability, error) { return panelcap.Parse(s) }

// IsFastPanel reports whether the panel in hints refreshes fast enough to
// animate. Slow (e-paper) panels get the settled frame only.
func IsFastPanel(hints textlayout.TextHints) bool {
	return hints.Capability.Fast()
}
