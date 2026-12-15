package source

// SetSnapshotForTest installs a fixed state without starting a process.
func SetSnapshotForTest(s Snapshot, p Policy) {
	state.Lock()
	defer state.Unlock()
	state.policy = NormalizePolicy(p)
	state.lines = append([]Line(nil), s.Lines...)
	state.running = s.Running
	state.seq = s.Sequence
}

// ResetForTest stops any process and returns to the default policy and an empty
// buffer.
func ResetForTest() {
	state.Lock()
	defer state.Unlock()
	state.stopLocked()
	state.refs = 0
	state.policy = DefaultPolicy()
	state.lines = nil
	state.seq = 0
}
