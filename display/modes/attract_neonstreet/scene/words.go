package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The street's signs: one district per run, four shopfronts. A name fits 8
// glyphs, so it is still legible on a sign a fifth of the panel wide.
var streetPool = [][4]string{
	{"RAMEN", "HOTEL", "BAR 24", "NOODLE"},
	{"NEO-MART", "PAWN", "CLINIC", "ARCADE"},
	{"SUSHI", "KARAOKE", "CYBER", "DOCTOR"},
	{"CHROME", "IMPLANTS", "TATTOO", "BAR 9"},
	{"BIO-BAR", "SYNTH", "NOODLE", "VIDEO"},
	{"PACHINKO", "TEA", "HOTEL", "REPAIR"},
	{"ARMORY", "SAKE", "CAPSULE", "24 HRS"},
	{"HOLO", "NET CAFE", "LIQUOR", "MOTEL"},
	{"DRAGON", "DUMPLING", "ARCADE", "BOOTH"},
	{"RAIN BAR", "CLOTHES", "WIRES", "PHARMACY"},
}

// streetFor is the district this run walks through; sign i hangs at slot i.
func streetFor(c *kit.Canvas) [4]string { return kit.Choose(c, streetPool, 0x1301) }
