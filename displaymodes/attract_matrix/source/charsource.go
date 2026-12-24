package source

// characterPool contains the 40 runes used for matrix rain columns:
// digits 0-9, uppercase A-Z and lowercase a-d.
var characterPool = []rune{
	// Digits 0-9
	48, 49, 50, 51, 52, 53, 54, 55, 56, 57,
	// Uppercase A-Z
	65, 66, 67, 68, 69, 70, 71, 72, 73, 74,
	75, 76, 77, 78, 79, 80, 81, 82, 83, 84,
	85, 86, 87, 88, 89, 90,
	// Lowercase a-d
	97, 98, 99, 100,
}

// CharacterPool returns the runes the rain draws from.
func CharacterPool() []rune {
	out := make([]rune, len(characterPool))
	copy(out, characterPool)
	return out
}
