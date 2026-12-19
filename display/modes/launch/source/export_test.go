package source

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
