package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The breaker's wording. The program name fits 16 glyphs; the layer name 10
// and the verb 9, so the status line ("<layer> 1/3 :: <verb> 100%") fits 32;
// the opening and closing lines fit 24.
type iceWords struct {
	program   string // the breaker, top left
	layer     string // what each defended layer is called
	verb      string // what the breaker is doing to it
	handshake string // before the first layer
	done      string // when the core falls
}

var icePool = []iceWords{
	{"ICE-BREAKER v7", "BLACK ICE", "CRACKING", "HANDSHAKE ...", "CORE COMPROMISED"},
	{"WINTERMUTE-9", "ICE WALL", "MELTING", "PROBING PORTS ...", "CORE UNFROZEN"},
	{"SKELETON KEY", "LOCK", "PICKING", "SEEKING TUMBLERS ...", "CORE UNLOCKED"},
	{"VIRUS-BLADE", "SENTRY", "CUTTING", "SHARPENING ...", "CORE SEVERED"},
	{"DECKER v3.1", "GATEWAY", "SPOOFING", "FORGING TOKEN ...", "CORE ENTERED"},
	{"NEEDLE", "FIREWALL", "THREADING", "FINDING A GAP ...", "CORE PIERCED"},
	{"ACID-BATH", "BARRIER", "ETCHING", "MIXING PAYLOAD ...", "CORE DISSOLVED"},
	{"CROWBAR.EXE", "ICE LAYER", "PRYING", "SETTING THE BAR ...", "CORE PRIED OPEN"},
	{"GHOST-WALKER", "WATCHDOG", "SLIPPING", "MUTING SENSORS ...", "CORE REACHED"},
	{"HARVESTER-2", "DEFENSE", "CONSUMING", "SPAWNING WORMS ...", "CORE CONSUMED"},
}

// iceFor is the wording this run uses.
func iceFor(c *kit.Canvas) iceWords { return kit.Choose(c, icePool, 0x801) }
