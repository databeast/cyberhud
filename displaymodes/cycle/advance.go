package cycle

import hostport "github.com/databeast/cyberhud/runtime"

// advanceSkippingSelf advances the mode on panelIndex, skipping "cycle" itself
// and any mode not in allowedModes (when non-empty). The loop is bounded to at
// most len(modes) iterations to guarantee termination.
func advanceSkippingSelf(panelIndex int, state hostport.ModeControl, allowedModes []string) string {
	modes, ok := state.Modes(panelIndex)
	if !ok {
		return ""
	}

	for i := 0; i < len(modes); i++ {
		next, err := state.Next(panelIndex)
		if err != nil {
			return ""
		}
		if next == ModeID {
			continue // skip self
		}
		if len(allowedModes) == 0 {
			return string(next) // no filter — any non-cycle mode is acceptable
		}
		if contains(allowedModes, string(next)) {
			return string(next) // matches configured mode list
		}
	}

	// Exhausted all modes — no valid target found; leave current unchanged.
	return string(state.Current(panelIndex))
}

// contains reports whether haystack contains needle.
func contains(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}
