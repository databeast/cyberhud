package source

import "time"

const defaultPollInterval = 500 * time.Millisecond

// Policy controls runtime behavior for USB bench detection.
type Policy struct {
	Poll          time.Duration // between fallback polling scans
	HoldUnplugged time.Duration // how long a disconnected device stays shown; 0 keeps it
	HideRootHubs  bool
	Substyle      string // "" (automatic) or one of the registry's sub-styles
}

// DefaultPolicy returns baseline USB bench behavior.
func DefaultPolicy() Policy {
	return Policy{
		Poll:          defaultPollInterval,
		HoldUnplugged: 0,
		HideRootHubs:  true,
		Substyle:      "",
	}
}
