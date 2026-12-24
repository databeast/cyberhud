package source

// Status is the state of the connection to the audio server.
type Status int

const (
	// StatusConnecting means the first connection attempt is still pending.
	// The meter shows as quiet until it resolves.
	StatusConnecting Status = iota
	// StatusLive means readings are arriving.
	StatusLive
	// StatusUnavailable means the audio server could not be reached.
	StatusUnavailable
)

// Channel is one channel's resolved meter reading.
type Channel struct {
	// Level is the meter's displayed level, 0 to 1 on the meter's decibel
	// scale, after attack and release smoothing.
	Level float64
	// Peak is the peak-hold marker, 0 to 1, never below Level.
	Peak float64
}

// Snapshot is the per-frame data vumeter styles render. The mode resolves it
// fully (scaling, smoothing, peak hold) before a style sees it.
type Snapshot struct {
	Status Status
	// Channels is one entry per metered channel, one or two. Empty when the
	// status is StatusUnavailable.
	Channels []Channel
}
