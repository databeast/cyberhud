package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The scanner's wording; every line fits 22 glyphs (the scan line reads
// "<scanning> 100%", so that one fits 17).
type bioWords struct {
	title    string // top of the panel
	align    string // before the first scan
	scanning string // while a scan runs
	fail     string // the first read
	ok       string // the second read
	subject  string // who it says you are
}

var bioPool = []bioWords{
	{"RETINAL SCAN", "ALIGN EYE", "SCANNING ...", "NO MATCH", "IDENTITY CONFIRMED", "SUBJECT: ADMINISTRATOR"},
	{"IRIS LOCK", "LOOK AT CAMERA", "READING IRIS", "NOT RECOGNIZED", "WELCOME BACK", "USER: DIRECTOR"},
	{"OCULAR AUTH", "HOLD STILL", "CAPTURING", "PATTERN REJECTED", "ACCESS PERMITTED", "CLEARANCE: LEVEL 9"},
	{"EYE-ID v4", "CENTER PUPIL", "ANALYZING", "READ ERROR", "AUTHENTICATED", "NAME: J. HALLORAN"},
	{"VAULT BIOMETRICS", "STEP FORWARD", "MATCHING", "UNKNOWN SUBJECT", "SUBJECT VERIFIED", "ROLE: ARCHIVIST"},
	{"RETINA CHECK", "EYES OPEN", "COMPARING", "FALSE POSITIVE", "MATCH FOUND", "OPERATOR: SYSTEM"},
	{"LUMEN SCAN", "OPEN WIDE", "MAPPING", "NO RECORD", "RECORD LOCATED", "FILE: CLASSIFIED"},
	{"DOOR 7 SECURITY", "PLEASE ALIGN", "VERIFYING", "TRY AGAIN", "DOOR UNLOCKED", "HELLO, ENGINEER"},
	{"GATE SENTRY", "FACE THE LENS", "SCORING", "SCORE TOO LOW", "SCORE 99.97", "BADGE: EXECUTIVE"},
	{"AUTH-EYE", "STAND BY", "SAMPLING", "DENIED", "GRANTED", "HOST: ROOT"},
}

// bioFor is the wording this run uses.
func bioFor(c *kit.Canvas) bioWords { return kit.Choose(c, bioPool, 0xC01) }
