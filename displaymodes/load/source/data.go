package source

// StrainKind names a resource a process can strain.
type StrainKind string

// StrainCPU is CPU time. Its Value is in cores: 1.0 is one core fully busy.
const StrainCPU StrainKind = "CPU"

// Strain is one way an item is straining the system.
type Strain struct {
	Kind StrainKind
	// Value is the current amount, smoothed for reading (FastTau), in the
	// kind's unit.
	Value float64
	// Severity is how much of a problem this is, [0,1], from the sustained
	// amount (SlowTau): a brief burst stays low, a sustained one climbs to 1.
	Severity float64
}

// Item is one thing straining the system: every process sharing a command
// name, merged. Name is the "what"; Strains are the "why".
type Item struct {
	Name      string
	Count     int      // processes merged into this item (1 = a single process)
	Strains   []Strain // at least one
	Severity  float64  // worst strain severity, [0,1]
	Lingering bool     // no longer straining; shown briefly before it leaves
}

// Machine is the whole-machine CPU context for the list.
type Machine struct {
	Busy      float64   // busy fraction [0,1], smoothed for reading (FastTau)
	Severity  float64   // sustained busy fraction [0,1] (SlowTau)
	CoreCount int       //
	History   []float64 // raw busy fraction per reading over HistoryWindow, oldest first
	Alarm     bool      // sustained load is at or above AlarmAt: the panel should draw the eye
}

// Snapshot is the per-frame data load styles render.
type Snapshot struct {
	OK      bool    // false until the first full interval has been sampled
	Machine Machine //
	Items   []Item  // things straining the system now, most severe first; empty when healthy
}
