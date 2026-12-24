package source

import "strings"

// Type is how one gauge is drawn.
type Type string

const (
	Linear    Type = "linear"    // horizontal bar filling left to right
	VLinear   Type = "vlinear"   // vertical bar filling bottom to top
	Segmented Type = "segmented" // horizontal bar in chunks, like an LED ladder
	Ring      Type = "ring"      // hollow ring filling clockwise
	Arc       Type = "arc"       // open dial sweep, like a speedometer
	Pie       Type = "pie"       // solid wedge filling clockwise
	Readout   Type = "readout"   // the number alone, as large as the tile allows
	LED       Type = "led"       // indicator lamp: lit, warning or off
	Sparkline Type = "sparkline" // recent history as a small graph
)

// Types is every gauge type, in the order the options list them.
var Types = []Type{Linear, VLinear, Segmented, Ring, Arc, Pie, Readout, LED, Sparkline}

// ParseType is the type s names, ignoring case and surrounding space.
func ParseType(s string) (Type, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, t := range Types {
		if string(t) == s {
			return t, true
		}
	}
	return "", false
}

// Level is how much attention a gauge's value asks for.
type Level int

const (
	LevelNormal Level = iota // inside every threshold
	LevelWarn                // past a warning threshold
	LevelCrit                // past a critical threshold
)
