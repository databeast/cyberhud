package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The trace's wording. The tracing label fits 16 glyphs (the line reads
// "<label>  HOP 5/6"), the verdict 17.
type netWords struct {
	tracing string // while the route is walked
	verdict string // when the target goes critical
}

var netPool = []netWords{
	{"TRACING ROUTE", "TARGET: ROOTED"},
	{"FOLLOWING PACKET", "TARGET: OWNED"},
	{"MAPPING PATH", "HOST: COMPROMISED"},
	{"HOPPING PROXIES", "TARGET: CRITICAL"},
	{"WALKING THE MESH", "NODE: DOWN"},
	{"PINGING RELAYS", "TARGET: IN RANGE"},
	{"TRACEROUTE", "ENDPOINT: BURNING"},
	{"SNIFFING LINKS", "TARGET: EXPOSED"},
	{"CHASING SIGNAL", "TARGET: FOUND"},
	{"CROSSING SUBNETS", "CORE: BREACHED"},
}

// netFor is the wording this run uses.
func netFor(c *kit.Canvas) netWords { return kit.Choose(c, netPool, 0x901) }
