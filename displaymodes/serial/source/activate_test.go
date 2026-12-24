package source

import "testing"

// Two regions showing serial share one monitor; the first to leave must not
// stop it for the other.
func TestMonitorStopsWithLastHolder(t *testing.T) {
	t.Cleanup(func() { Deactivate(); Deactivate() })

	running := func() bool {
		state.RLock()
		defer state.RUnlock()
		return state.stopCh != nil
	}

	Activate()
	Activate()
	Deactivate()
	if !running() {
		t.Fatal("monitor stopped while a region still holds it")
	}
	Deactivate()
	if running() {
		t.Fatal("monitor still running after the last holder left")
	}
	Deactivate() // no holder: no-op, must not go negative
	Activate()
	if !running() {
		t.Fatal("monitor did not restart after an extra Deactivate")
	}
}
