package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The tape's label, as written on the cassette: a tape number and a title,
// within 27 glyphs. The deck itself always says PLAY, since the tape runs
// left to right.
var tapeLabels = []string{
	"TAPE 07 // GHOST_PROTOCOL A",
	"TAPE 12 // NEON_RAIN SIDE B",
	"TAPE 03 // DEAD_DROP_RADIO",
	"TAPE 31 // BLACKOUT_SESSION",
	"TAPE 19 // SIGNAL_LOST A",
	"TAPE 44 // MIDNIGHT_RUNNER",
	"TAPE 08 // CHROME_HEARTS B",
	"TAPE 26 // WIRED_FOR_SOUND",
	"TAPE 51 // LAST_TRAIN_OUT",
	"TAPE 02 // STATIC_BLOOM A",
}

// labelFor is the cassette label this run uses.
func labelFor(c *kit.Canvas) string { return kit.Choose(c, tapeLabels, 0x1001) }
