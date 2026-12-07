package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The tape's wording. The message is upper-case ASCII ending in four spaces, so
// the loop leaves a gap before it repeats (it is also what the holes encode).
// The reader's name fits 17 glyphs, the block name 5 and the status 8.
type tapeWords struct {
	message string
	reader  string
	block   string // "<block> 00123" at the right
	status  string // blinks under the reader's name
}

var tapePool = []tapeWords{
	{"CONNECT TO SENTINEL MAINFRAME AND DISABLE ALL SECURITY PROTOCOLS    ", "TAPE READER MK II", "BLOCK", "READING"},
	{"LOAD PROGRAM GHOST AND OVERRIDE THE NIGHT WATCH ROUTINE    ", "PUNCH RDR 2000", "BLOCK", "LOADING"},
	{"UNLOCK VAULT DOOR SEVEN AND SILENCE THE ALARM BELLS    ", "TELETYPE ASR-33", "LINE", "DECODING"},
	{"THE ORACLE IS AWAKE AND IT KNOWS WHAT YOU HAVE DONE    ", "ORACLE READER", "BLOCK", "READING"},
	{"TRANSFER ALL FUNDS TO ACCOUNT ZERO BEFORE THE AUDIT    ", "FERRANTI MK I", "FRAME", "CHECKING"},
	{"SHUT DOWN THE REACTOR COOLING LOOP AT MIDNIGHT    ", "TAPE STATION 4", "BLOCK", "SYNCING"},
	{"OPEN THE GATES AND LET THE MACHINES IN    ", "SIGNAL CORPS RDR", "SLOT", "RUNNING"},
	{"IF YOU CAN READ THIS THE TAPE STILL WORKS    ", "ARCHIVE READER", "BLOCK", "SCANNING"},
	{"DISPATCH THE PATCH TO EVERY NODE ON THE NETWORK    ", "RELAY READER", "PKT", "SENDING"},
	{"ERASE THE LOGS AND LEAVE NO TRACE OF THE VISIT    ", "WIPE READER", "BLOCK", "ERASING"},
}

// tapeFor is the wording this run uses.
func tapeFor(c *kit.Canvas) tapeWords { return kit.Choose(c, tapePool, 0xF01) }
