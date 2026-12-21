package color

import "image/color"

// BuildSlice maps a slice of boolean states through a BinaryPalette.
// Returns nil when enabled is false. Returns an empty non-nil slice when states
// is empty and enabled is true.
func BuildSlice(states []bool, palette BinaryPalette, enabled bool) []color.Color {
	if !enabled {
		return nil
	}
	result := make([]color.Color, len(states))
	for i, s := range states {
		result[i] = palette.Select(s)
	}
	return result
}
