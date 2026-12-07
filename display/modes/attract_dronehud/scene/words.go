package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The HUD's wording. Tags fit 4 glyphs plus a two-digit number, the battery name
// 4, the tracking line 12 (it reads "<tracking> 3") and the lock line 14, so
// the footer's three items never collide.
type droneWords struct {
	tag      string // prefix of each tracked box: "T-" gives T-01
	battery  string // footer, left
	tracking string // footer, centre, until the lock
	locked   string // footer, centre, once locked
}

var dronePool = []droneWords{
	{"T-", "BAT", "TRACKING", "TARGET LOCKED"},
	{"HV-", "PWR", "ACQUIRING", "HOSTILE LOCKED"},
	{"ID-", "CELL", "SCANNING", "MATCH FOUND"},
	{"C-", "BAT", "TAGGING", "CONTACT LOCKED"},
	{"X-", "FUEL", "SWEEPING", "BOGEY LOCKED"},
	{"V-", "PWR", "FOLLOWING", "VEHICLE LOCKED"},
	{"P-", "BAT", "WATCHING", "SUSPECT LOCKED"},
	{"K-", "CELL", "SORTING", "PRIORITY SET"},
	{"A-", "BAT", "RANGING", "RANGE LOCKED"},
	{"S-", "PWR", "LOCATING", "SOURCE FOUND"},
}

// droneFor is the wording this run uses.
func droneFor(c *kit.Canvas) droneWords { return kit.Choose(c, dronePool, 0xD01) }
