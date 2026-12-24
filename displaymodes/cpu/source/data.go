package source

// Snapshot is the per-frame data cpu styles render.
type Snapshot struct {
	// Cores holds each core's busy fraction [0,1], indexed by core number.
	// Nil means no sample exists yet (utilization needs two readings).
	Cores []float64
}
