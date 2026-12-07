package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The console's lettering. The machine's name fits 8 glyphs, the console's 16,
// the bank names 7 and 4, the halt lamp 4 and the closing line 20.
type panelWords struct {
	machine  string
	console  string
	address  string // the upper LED bank
	data     string // the lower LED bank
	halt     string // the lamp that lights when the program ends
	complete string // painted along the bottom once it has
}

var panelPool = []panelWords{
	{"KENBAK-2", "OPERATOR CONSOLE", "ADDRESS", "DATA", "HALT", "PROGRAM COMPLETE"},
	{"IMSAI-8", "FRONT PANEL", "ADDR", "DATA", "STOP", "RUN ENDED"},
	{"PDP-X", "MAINTENANCE PANEL", "MA", "MB", "HALT", "JOB FINISHED"},
	{"ALTAIR-9", "SWITCH PANEL", "ADDR", "DATA", "WAIT", "EXAMINE DONE"},
	{"ORION-1", "MASTER CONSOLE", "PC", "ACC", "IDLE", "END OF PROGRAM"},
	{"COLOSSUS", "CONTROL DECK", "ADDR", "REG", "STOP", "COMPUTATION DONE"},
	{"ZUSE-4", "OPERATOR DESK", "STORE", "WORD", "HALT", "RESULT READY"},
	{"MERIDIAN", "CPU PANEL", "BUS", "DATA", "HALT", "ALL TASKS DONE"},
	{"NOVA-12", "SERVICE PANEL", "ADDR", "DATA", "DONE", "PROGRAM ENDED"},
	{"TITAN-7", "CORE MONITOR", "ADDR", "WORD", "STOP", "SHUTDOWN COMPLETE"},
}

// panelFor is the lettering this run uses.
func panelFor(c *kit.Canvas) panelWords { return kit.Choose(c, panelPool, 0x1101) }
