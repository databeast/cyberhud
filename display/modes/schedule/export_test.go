package schedule

import "github.com/databeast/cyberhud/display/modes/schedule/source"

// seedSnapshot makes BuildView render a fixed calendar state without a
// background fetch.
func seedSnapshot(s source.Snapshot) {
	fixed := s
	fixed.Events = append([]source.Event(nil), s.Events...)
	snapshotNow = func() source.Snapshot { return fixed }
}

// resetSnapshot restores BuildView's live calendar state.
func resetSnapshot() { snapshotNow = source.SnapshotNow }
