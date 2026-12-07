package scene

import kit "github.com/databeast/cyberhud/display/modes/attractkit"

// The monitor's wording. The title fits 12 glyphs and the subline 19, the pulse
// name 6 and its unit 4, the alarm 20 and the flatline 12, each gauge label 6.
// The first gauge climbs into the red, the second falls into it, the third
// climbs: label them to match.
type bioWords struct {
	title  string
	sub    string
	pulse  string // "<pulse> 072 <unit>"
	unit   string
	gauges [3]string
	alarm  string // blinks when the gauges go critical
	flat   string // blinks once the trace goes flat
}

var bioPool = []bioWords{
	{"BIOHAZARD", "LEVEL 4 CONTAINMENT", "PULSE", "BPM", [3]string{"CONTAM", "O2", "CORE T"}, "CONTAINMENT BREACH", "FLATLINE"},
	{"OUTBREAK", "WARD 9 QUARANTINE", "HEART", "BPM", [3]string{"VIRAL", "VENTS", "FEVER"}, "QUARANTINE FAILED", "NO PULSE"},
	{"SPORE LAB", "SEALED CHAMBER", "SUBJ", "BPM", [3]string{"SPORES", "FILTER", "HUMID"}, "SEAL INTEGRITY LOST", "SUBJECT LOST"},
	{"PATHOGEN-X", "CULTURE ROOM B", "HOST", "BPM", [3]string{"LOAD", "IMMUNE", "TEMP"}, "CULTURE ESCAPED", "HOST DOWN"},
	{"TOXIN ALERT", "CHEM VAULT 3", "PULSE", "BPM", [3]string{"TOXIN", "SCRUB", "HEAT"}, "VAULT BREACH", "FLATLINE"},
	{"CONTAGION", "ISOLATION UNIT", "PATIENT", "BPM", [3]string{"INFECT", "PRESS", "DOSE"}, "ISOLATION BROKEN", "CODE BLUE"},
	{"GENE LAB", "SPLICE SUITE 2", "SAMPLE", "BPM", [3]string{"MUTATE", "SERUM", "CORE T"}, "SPECIMEN LOOSE", "DEAD SAMPLE"},
	{"PLAGUE WING", "SUBLEVEL 6", "PULSE", "BPM", [3]string{"BLOOM", "OZONE", "FEVER"}, "AIRBORNE RELEASE", "SILENCE"},
	{"LEVEL 5 LAB", "REDLINE ACCESS", "TEST", "BPM", [3]string{"AGENT", "VACUUM", "CORE T"}, "REDLINE ALARM", "FLATLINE"},
	{"BIOSEAL", "CLEANROOM 12", "CREW", "BPM", [3]string{"DECAY", "FLOW", "TEMP"}, "SEALS FAILING", "CREW LOST"},
}

// bioFor is the wording this run uses.
func bioFor(c *kit.Canvas) bioWords { return kit.Choose(c, bioPool, 0xE01) }
