package pngpanel

import (
	"os"
	"testing"

	"github.com/databeast/cyberhud/hardware/panelcap"
	"pgregory.net/rapid"
)

// A PNGPanel constructed with ColorModeGrayscale returns GrayscaleFast from
// TextHints().Capability, not the full-color capability.

func TestProperty_GrayscaleCapability_BugCondition(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		width := rapid.IntRange(1, 4096).Draw(t, "width")
		height := rapid.IntRange(1, 4096).Draw(t, "height")

		panel, err := New(
			WithDimensions(width, height),
			WithColorMode(ColorModeGrayscale),
			WithOutputDir(os.TempDir()),
		)
		if err != nil {
			t.Fatalf("unexpected construction error: %v", err)
		}

		hints := panel.TextHints()

		// Grayscale panels advertise GrayscaleFast.
		if hints.Capability != panelcap.GrayscaleFast {
			t.Fatalf("TextHints().Capability = %d (CapColorFast), want %d (CapGrayscaleFast) for grayscale panel with dimensions (%d, %d)",
				hints.Capability, panelcap.GrayscaleFast, width, height)
		}
	})
}
