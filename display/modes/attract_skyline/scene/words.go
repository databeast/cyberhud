package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The overhead link's wording. The headline fits 26 glyphs; the two sub names
// fit 8 each (the line reads "<up> 100%  //  <lag> 12ms").
type skyWords struct {
	headline string // resolves out of noise over the city
	up       string
	lag      string
}

var skyPool = []skyWords{
	{"NEURAL LINK ESTABLISHED", "UPLINK", "LATENCY"},
	{"DREAM SYNC COMPLETE", "SYNC", "PING"},
	{"GHOST IN THE SKY ONLINE", "SIGNAL", "LAG"},
	{"CITY MESH HANDSHAKE OK", "MESH", "DELAY"},
	{"SATELLITE LOCK ACQUIRED", "CARRIER", "PING"},
	{"CORTEX BRIDGE OPEN", "BRIDGE", "LATENCY"},
	{"WELCOME TO THE GRID", "GRID", "JITTER"},
	{"MEMORY STREAM CONNECTED", "STREAM", "LAG"},
	{"STRATUS RELAY ONLINE", "RELAY", "PING"},
	{"NEON CITY LINK ALIVE", "LINK", "DELAY"},
}

// skyFor is the wording this run uses.
func skyFor(c *kit.Canvas) skyWords { return kit.Choose(c, skyPool, 0xB01) }
