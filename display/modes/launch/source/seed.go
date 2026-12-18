package source

// Seed installs a fixed output state without starting a process, for a
// caller that supplies the output itself (the snapshot tests).
func Seed(s Snapshot, p Policy) {
	state.Lock()
	defer state.Unlock()
	state.policy = p
	state.lines = append([]Line(nil), s.Lines...)
	state.running = s.Running
	state.seq = s.Sequence
}

// Reset stops any process and returns to the default policy and an empty
// buffer.
func Reset() {
	state.Lock()
	defer state.Unlock()
	state.stopLocked()
	state.refs = 0
	state.policy = DefaultPolicy()
	state.lines = nil
	state.seq = 0
}
