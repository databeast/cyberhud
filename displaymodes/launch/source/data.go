package source

// Kind says where a line of output came from.
type Kind uint8

const (
	KindOut    Kind = iota // the process's stdout
	KindErr                // the process's stderr
	KindStatus             // a note from the mode itself: exit status, start failure
)

// Line is one line of sanitized (printable ASCII) output.
type Line struct {
	Text string
	Kind Kind
}

// Snapshot is a read-only view of the launched process and its output.
type Snapshot struct {
	Sequence uint64 // changes whenever the visible content changes
	Command  string
	Running  bool
	Lines    []Line // oldest first, stdout and stderr in arrival order
}
