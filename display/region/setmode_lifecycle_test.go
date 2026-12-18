package region_test

import (
	"image"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface"
)

// --- Mock ModeInstance for lifecycle testing ---

// lifecycleMock records Activate/Deactivate calls with sequence numbers
// to verify ordering guarantees.
type lifecycleMock struct {
	id              string
	activateCount   int
	deactivateCount int
	activateSeq     int // global sequence number when Activate was called
	deactivateSeq   int // global sequence number when Deactivate was called

	// Optional: block Deactivate for timeout testing.
	deactivateBlock time.Duration

	// Optional: panic in Activate.
	activatePanic interface{}

	seq *int32 // shared atomic counter for ordering
}

func newLifecycleMock(id string, seq *int32) *lifecycleMock {
	return &lifecycleMock{id: id, seq: seq}
}

func (m *lifecycleMock) ID() string { return m.id }

func (m *lifecycleMock) Activate() {
	if m.activatePanic != nil {
		panic(m.activatePanic)
	}
	m.activateCount++
	m.activateSeq = int(atomic.AddInt32(m.seq, 1))
}

func (m *lifecycleMock) Deactivate() {
	if m.deactivateBlock > 0 {
		time.Sleep(m.deactivateBlock)
	}
	m.deactivateCount++
	m.deactivateSeq = int(atomic.AddInt32(m.seq, 1))
}

func (m *lifecycleMock) ActionHandler() modeapi.Handler { return nil }

func (m *lifecycleMock) BuildView() style.ViewData {
	return style.ViewData{}
}

func (m *lifecycleMock) RenderCacheKey() uint32 { return 0 }

// --- Helper to create a Region with a ModeFactory ---

func newTestSetModeRegion() (*region.Region, *int32) {
	bounds := image.Rect(0, 0, 100, 100)
	surf := surface.New(bounds)
	r := region.NewRegion("test", bounds, surf)
	seq := new(int32)
	return r, seq
}

// --- Tests ---

// TestSetMode_SuccessfulSwitch_OldDeactivatedAfterNewActivated verifies that on a
// successful mode switch, the old instance's Deactivate is called AFTER the new
// instance's Activate succeeds, and the new instance is stored.

func TestSetMode_SuccessfulSwitch_OldDeactivatedAfterNewActivated(t *testing.T) {
	r, seq := newTestSetModeRegion()

	oldInstance := newLifecycleMock("old-mode", seq)
	newInstance := newLifecycleMock("new-mode", seq)

	// Pre-set the old instance as the active one.
	r.TestSetInstance(oldInstance)
	r.TestSetMode("old-mode")

	// Configure ModeFactory to return newInstance for "new-mode".
	r.SetModeFactory(func(mid modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		id := string(mid)
		if id == "new-mode" {
			return newInstance, true
		}
		return nil, false
	})

	err := region.SetModeForTesting(r, "new-mode")
	if err != nil {
		t.Fatalf("SetMode() returned unexpected error: %v", err)
	}

	// Verify new instance is now stored.
	if r.Instance() != newInstance {
		t.Fatal("expected new instance to be stored as active")
	}

	// Verify mode field updated.
	if r.CurrentMode() != "new-mode" {
		t.Fatalf("CurrentMode()=%q, want %q", r.CurrentMode(), "new-mode")
	}

	// Verify Activate was called on new instance.
	if newInstance.activateCount != 1 {
		t.Fatalf("new instance Activate called %d times, want 1", newInstance.activateCount)
	}

	// Verify Deactivate was called on old instance.
	if oldInstance.deactivateCount != 1 {
		t.Fatalf("old instance Deactivate called %d times, want 1", oldInstance.deactivateCount)
	}

	// CRITICAL: Verify ordering — new Activate BEFORE old Deactivate.
	if newInstance.activateSeq >= oldInstance.deactivateSeq {
		t.Fatalf("ordering violation: new.Activate (seq=%d) should be before old.Deactivate (seq=%d)",
			newInstance.activateSeq, oldInstance.deactivateSeq)
	}
}

// TestSetMode_UnknownMode_ErrorReturnedPreviousUnchanged verifies that when SetMode
// is called with an unknown mode ID, it returns an error, leaves the previous
// instance unchanged, and does NOT call Deactivate on the previous instance.

func TestSetMode_UnknownMode_ErrorReturnedPreviousUnchanged(t *testing.T) {
	r, seq := newTestSetModeRegion()

	oldInstance := newLifecycleMock("current", seq)
	r.TestSetInstance(oldInstance)
	r.TestSetMode("current")

	// Configure ModeFactory to return false for unknown modes.
	r.SetModeFactory(func(mid modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		_ = mid
		return nil, false
	})

	err := region.SetModeForTesting(r, "nonexistent")
	if err == nil {
		t.Fatal("SetMode() should return error for unknown mode")
	}

	// Previous instance should remain unchanged.
	if r.Instance() != oldInstance {
		t.Fatal("previous instance should remain active after unknown mode error")
	}

	// Mode should remain unchanged.
	if r.CurrentMode() != "current" {
		t.Fatalf("CurrentMode()=%q, want %q", r.CurrentMode(), "current")
	}

	// Deactivate should NOT have been called on the previous instance.
	if oldInstance.deactivateCount != 0 {
		t.Fatalf("old instance Deactivate called %d times, want 0", oldInstance.deactivateCount)
	}
}

// TestSetMode_FactoryPanicRecovery verifies that when the ModeFactory (factory) panics,
// SetMode recovers, returns an error, and the previous instance remains unchanged.

func TestSetMode_FactoryPanicRecovery(t *testing.T) {
	r, seq := newTestSetModeRegion()

	oldInstance := newLifecycleMock("stable", seq)
	r.TestSetInstance(oldInstance)
	r.TestSetMode("stable")

	// Configure ModeFactory to panic.
	r.SetModeFactory(func(mid modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		_ = mid
		panic("factory exploded")
	})

	err := region.SetModeForTesting(r, "broken")
	if err == nil {
		t.Fatal("SetMode() should return error when factory panics")
	}

	// Previous instance should remain unchanged.
	if r.Instance() != oldInstance {
		t.Fatal("previous instance should remain active after factory panic")
	}

	// Mode should remain unchanged.
	if r.CurrentMode() != "stable" {
		t.Fatalf("CurrentMode()=%q, want %q", r.CurrentMode(), "stable")
	}

	// Deactivate should NOT have been called on the previous instance.
	if oldInstance.deactivateCount != 0 {
		t.Fatalf("old instance Deactivate called %d times, want 0", oldInstance.deactivateCount)
	}
}

// TestSetMode_ActivatePanicRecovery verifies that when Activate panics on the new
// instance, SetMode recovers, calls Deactivate on the new instance (cleanup), and
// retains the previous instance.

func TestSetMode_ActivatePanicRecovery(t *testing.T) {
	r, seq := newTestSetModeRegion()

	oldInstance := newLifecycleMock("stable", seq)
	r.TestSetInstance(oldInstance)
	r.TestSetMode("stable")

	panicInstance := newLifecycleMock("panicky", seq)
	panicInstance.activatePanic = "activate boom"

	// Configure ModeFactory to return the panicky instance.
	r.SetModeFactory(func(mid modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		id := string(mid)
		if id == "panicky" {
			return panicInstance, true
		}
		return nil, false
	})

	err := region.SetModeForTesting(r, "panicky")
	if err == nil {
		t.Fatal("SetMode() should return error when Activate panics")
	}

	// Previous instance should remain unchanged.
	if r.Instance() != oldInstance {
		t.Fatal("previous instance should remain active after Activate panic")
	}

	// Mode should remain unchanged.
	if r.CurrentMode() != "stable" {
		t.Fatalf("CurrentMode()=%q, want %q", r.CurrentMode(), "stable")
	}

	// Deactivate should have been called on the new (panicky) instance as cleanup.
	if panicInstance.deactivateCount != 1 {
		t.Fatalf("panicky instance Deactivate called %d times, want 1 (cleanup)", panicInstance.deactivateCount)
	}

	// Deactivate should NOT have been called on the old instance.
	if oldInstance.deactivateCount != 0 {
		t.Fatalf("old instance Deactivate called %d times, want 0", oldInstance.deactivateCount)
	}
}

// blockingMock is a mode whose Deactivate waits for release, and which
// records whether it was activated while an earlier instance of the same mode
// was still deactivating.
type blockingMock struct {
	id      string
	release <-chan struct{} // nil: Deactivate returns at once
	busy    *atomic.Int32   // deactivations of this mode still running
	overlap *atomic.Bool    // set when Activate saw busy > 0
}

func (m *blockingMock) ID() string { return m.id }
func (m *blockingMock) Activate() {
	if m.busy.Load() > 0 {
		m.overlap.Store(true)
	}
}
func (m *blockingMock) Deactivate() {
	m.busy.Add(1)
	defer m.busy.Add(-1)
	if m.release != nil {
		<-m.release
	}
}
func (m *blockingMock) ActionHandler() modeapi.Handler { return nil }
func (m *blockingMock) BuildView() style.ViewData      { return style.ViewData{} }
func (m *blockingMock) RenderCacheKey() uint32         { return 0 }

// A slow Deactivate does not hold up the switch (Req 36.1), and the same mode
// is not activated again until it has finished (Req 36.3).
func TestSlowDeactivateDoesNotBlockTheSwitch(t *testing.T) {
	vd, err := region.NewVirtualDisplay(image.Rect(0, 0, 100, 100))
	if err != nil {
		t.Fatal(err)
	}
	rm := region.NewRegionManager(vd)
	if err := rm.Allocate(region.RegionSpec{Name: "r", Bounds: vd.Bounds()}); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	busy, overlap := new(atomic.Int32), new(atomic.Bool)
	var slowOnce sync.Once
	rm.SetModeFactory(func(mid modeapi.ModeID, _ modeapi.Env) (modeapi.ModeInstance, bool) {
		id := string(mid)
		m := &blockingMock{id: id, busy: busy, overlap: overlap}
		if id == "slow" {
			// Only the first slow instance blocks its Deactivate.
			slowOnce.Do(func() { m.release = release })
		}
		return m, true
	})
	if err := rm.SetMode("r", "slow"); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	if err := rm.SetMode("r", "fast"); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("switching away from a mode with a slow Deactivate took %v", took)
	}

	// Switching back to slow waits for its first instance to finish.
	back := make(chan error, 1)
	go func() { back <- rm.SetMode("r", "slow") }()
	select {
	case err := <-back:
		t.Fatalf("re-activating slow returned (%v) while its Deactivate was still running", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-back:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("re-activating slow never finished")
	}
	if overlap.Load() {
		t.Error("slow was activated while its previous instance was still deactivating")
	}
}
