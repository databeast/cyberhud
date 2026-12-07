package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The alarm windows' wording. Titles stay within 8 glyphs and bodies within 18,
// so a window never clips; the banner's two big words within 8 and its subline
// within 27.

type popup struct{ title, body string }

// popupPool is the windows the pile is drawn from; a run shows eight of them.
var popupPool = []popup{
	{"WARNING", "FIREWALL BREACHED"},
	{"ALERT", "INTRUDER DETECTED"},
	{"TRACE", "3 HOPS REMAINING"},
	{"SYSTEM", "ROOT ACCESS: ON"},
	{"ERROR", "0xDEADBEEF"},
	{"CAUTION", "ICE DETECTED"},
	{"SECURITY", "LOCKDOWN INITIATED"},
	{"CRITICAL", "MAINFRAME EXPOSED"},
	{"FATAL", "KERNEL PANIC"},
	{"AUTH", "PASSWORD REJECTED"},
	{"ALERT", "UNKNOWN PROCESS"},
	{"WARNING", "PORT SCAN FOUND"},
	{"NETWORK", "PACKET STORM"},
	{"SENTRY", "CAMERAS OFFLINE"},
	{"BREACH", "SECTOR 7 OPEN"},
	{"ERROR", "SEGFAULT AT 0x00"},
	{"WARNING", "LOG TAMPERING"},
	{"SECURITY", "BADGE CLONED"},
	{"ALERT", "SATELLITE LOST"},
	{"CRITICAL", "CORE TEMP 98C"},
	{"SYSTEM", "ADMIN LOCKED OUT"},
	{"DEFENSE", "COUNTERMEASURES"},
	{"TRACE", "SIGNAL LOCATED"},
	{"ERROR", "ACCESS VIOLATION"},
}

// stuckPool is the window with the progress bar that sticks at 99%. Every body
// ends in 99% to match the bar.
var stuckPool = []popup{
	{"UPLOAD", "DOWNLOADING 99%"},
	{"EXFIL", "COPYING 99%"},
	{"UPLOAD", "SENDING 99%"},
	{"DECRYPT", "CRACKING 99%"},
	{"WIPE", "ERASING LOGS 99%"},
	{"INSTALL", "BACKDOOR 99%"},
	{"SYNC", "MIRRORING 99%"},
	{"PATCH", "INJECTING 99%"},
	{"TRANSFER", "SECRETS 99%"},
	{"SCAN", "INDEXING 99%"},
}

// banner is the giant message the pile resolves into: two big words and a
// subline.
type banner struct{ first, second, sub string }

var bannerPool = []banner{
	{"ACCESS", "GRANTED", "WELCOME BACK, ADMINISTRATOR"},
	{"ROOT", "OBTAINED", "YOU OWN THIS MACHINE"},
	{"SYSTEM", "UNLOCKED", "ALL DOORS ARE OPEN"},
	{"FIREWALL", "DOWN", "NOTHING STANDS IN YOUR WAY"},
	{"IDENTITY", "SPOOFED", "WELCOME, DIRECTOR"},
	{"GATE", "OPEN", "THE NETWORK IS WIDE OPEN"},
	{"PASSWORD", "ACCEPTED", "HELLO AGAIN, SYSADMIN"},
	{"TRACE", "BLOCKED", "THEY WILL NEVER FIND YOU"},
	{"SECURITY", "DISABLED", "HAVE A NICE DAY"},
	{"CORE", "BREACHED", "ALL DEFENSES ARE OFFLINE"},
}

// popupsWords is the wording of one run.
type popupsWords struct {
	windows []popup // the pile, in the order the windows appear
	banner  banner
}

// wordsFor is the wording this run uses: eight windows from the pool with the
// stuck-progress one fourth, and a banner.
func wordsFor(c *kit.Canvas) popupsWords {
	w := kit.Sample(c, popupPool, 8, 0x501)
	stuck := kit.Choose(c, stuckPool, 0x502)
	w = append(w[:3], append([]popup{stuck}, w[3:]...)...)
	return popupsWords{windows: w, banner: kit.Choose(c, bannerPool, 0x503)}
}
