package testsnapshot

import (
	"strings"

	"github.com/databeast/cyberhud/display/style"
)

// CategoryFor is the display category that simulates a panel of capability c:
// its colour mode, and on a slow panel the slow-refresh hints, so a style for a
// slow panel is snapshotted the way it draws on one.
func CategoryFor(c style.Capability) DisplayCategory {
	switch c {
	case style.MonoSlow:
		return CategoryMonoSlow
	case style.MonoFast:
		return CategoryMono
	case style.GrayscaleSlow:
		return CategoryGrayscaleSlow
	case style.GrayscaleFast:
		return CategoryGrayscale
	case style.ColorSlow:
		return CategoryColorSlow
	default:
		return CategoryColor
	}
}

// capabilities is every capability, for matching a style name's prefix.
var capabilities = []style.Capability{
	style.MonoSlow, style.MonoFast, style.GrayscaleSlow, style.GrayscaleFast, style.ColorSlow, style.ColorFast,
}

// CategoryForName is the display category for the style named name, read from
// its capability prefix (e.g. "grayscale-slow-296x128" is a grayscale slow
// panel). A name without one of the six prefixes is CategoryColor.
func CategoryForName(name string) DisplayCategory {
	for _, c := range capabilities {
		if strings.HasPrefix(name, c.String()+"-") {
			return CategoryFor(c)
		}
	}
	return CategoryColor
}
