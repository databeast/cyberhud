package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The flight's wording. The gate name fits 9 glyphs (it is set inside the gate),
// the counter name 12 and the depth name 7 (they share one footer row), the core
// message 14.
type flyWords struct {
	gate    string // painted on each gate
	counter string // "<counter> 3/5" in the footer
	depth   string // "<depth> 0x1A2B" in the footer
	core    string // at the end of the tunnel
}

var flyPool = []flyWords{
	{"FIREWALL", "FIREWALLS", "DEPTH", "CORE REACHED"},
	{"ICE WALL", "WALLS", "DEPTH", "VAULT OPEN"},
	{"CHECKPT", "CHECKPOINTS", "RANGE", "CORE EXPOSED"},
	{"BLAST DR", "DOORS", "DEPTH", "INNER SANCTUM"},
	{"SENTRY", "SENTRIES", "DEPTH", "THE HEART"},
	{"AIRLOCK", "AIRLOCKS", "LEVEL", "REACTOR HOT"},
	{"BARRIER", "BARRIERS", "DEPTH", "SIGNAL FOUND"},
	{"TOLLGATE", "TOLLS PAID", "MILE", "DATA CORE"},
	{"SEAL", "SEALS", "DEPTH", "NO MORE WALLS"},
	{"FILTER", "FILTERS", "STACK", "ROOT NODE"},
}

// flyFor is the wording this run uses.
func flyFor(c *kit.Canvas) flyWords { return kit.Choose(c, flyPool, 0xA01) }
