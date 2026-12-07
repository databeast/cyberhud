package region

import (
	"image"
	"strings"
	"sync"
	"testing"
	"time"
)

// handoffFixture is a manager with one region whose factory serves a, b, c and
// a mode whose Activate panics.
func handoffFixture(t *testing.T) (*RegionManager, *Region) {
	t.Helper()
	quietLogs(t)
	rm := newManager(t, 10, 10)
	if err := rm.Allocate(RegionSpec{Name: "r", Bounds: image.Rect(0, 0, 10, 10), Modes: []string{"a", "b", "c", "bad"}}); err != nil {
		t.Fatal(err)
	}
	r, _ := rm.Region(0)
	r.SetModeFactory(factoryOf(nil,
		&stubInstance{id: "a"}, &stubInstance{id: "b"}, &stubInstance{id: "c"},
		&stubInstance{id: "bad", activateFn: func() { panic("no") }},
	))
	if err := r.SetMode("a"); err != nil {
		t.Fatal(err)
	}
	return rm, r
}

func TestModeChangesApplyInlineWhenNoLoopRuns(t *testing.T) {
	rm, r := handoffFixture(t)
	if err := rm.SetMode("r", "b"); err != nil {
		t.Fatal(err)
	}
	if r.CurrentMode() != "b" || r.Instance().ID() != "b" {
		t.Fatalf("mode %q instance %q, want b applied immediately", r.CurrentMode(), r.Instance().ID())
	}
	if err := rm.SetMode("r", "bad"); err == nil || !strings.Contains(err.Error(), "no") {
		t.Fatalf("inline activation failure must be returned, got %v", err)
	}
}

func TestModeChangesAreQueuedWhileALoopOwnsTheRegions(t *testing.T) {
	rm, r := handoffFixture(t)
	rm.acquireForLoop()
	before := r.Instance()

	if err := rm.SetMode("r", " B "); err != nil {
		t.Fatal(err)
	}
	if r.Instance() != before || r.CurrentMode() != "a" {
		t.Fatal("a queued change touched the instance off the render goroutine")
	}
	select {
	case <-rm.wake:
	default:
		t.Fatal("the loop was not woken")
	}

	if changed := rm.applyPendingModes(); len(changed) != 1 || changed[0] != r {
		t.Fatalf("applyPendingModes changed %v", changed)
	}
	if r.CurrentMode() != "b" || r.Instance().ID() != "b" {
		t.Fatalf("after apply: mode %q instance %q", r.CurrentMode(), r.Instance().ID())
	}
	if r.pending.Load() != nil {
		t.Error("the applied request is still pending")
	}
	if changed := rm.applyPendingModes(); len(changed) != 0 {
		t.Errorf("a second apply changed %v", changed)
	}
}

func TestQueuedRequestsStillValidateSynchronously(t *testing.T) {
	rm, r := handoffFixture(t)
	rm.SetModeValidator(func(m string) bool { return m != "ghost" })
	rm.acquireForLoop()

	if err := rm.SetMode("r", "ghost"); err == nil {
		t.Error("an unregistered mode was queued")
	}
	if err := rm.SetMode("r", "wifi"); err == nil {
		t.Error("a mode outside the allow-list was queued")
	}
	if err := rm.SetMode("nobody", "a"); err == nil {
		t.Error("an unknown region was accepted")
	}
	if r.pending.Load() != nil {
		t.Error("a rejected request left something pending")
	}
}

func TestQueuedNextAndPrevStepFromThePendingMode(t *testing.T) {
	rm, r := handoffFixture(t)
	rm.acquireForLoop()

	first, _ := rm.Next(0)
	second, _ := rm.Next(0)
	if first != "b" || second != "c" {
		t.Fatalf("Next, Next = %q, %q; want b, c (the second must step from the pending b)", first, second)
	}
	if got, _ := rm.Prev(0); got != "b" {
		t.Fatalf("Prev = %q, want b", got)
	}
	if got, _ := rm.Set(0, "C"); got != "c" {
		t.Fatalf("Set = %q, want the normalized requested mode", got)
	}
	rm.applyPendingModes()
	if r.CurrentMode() != "c" {
		t.Fatalf("applied mode = %q, want the last request c", r.CurrentMode())
	}
}

func TestFailedQueuedChangeIsDroppedAndThePreviousModeKept(t *testing.T) {
	rm, r := handoffFixture(t)
	rm.acquireForLoop()

	if err := rm.SetMode("r", "bad"); err != nil {
		t.Fatalf("queuing returned %v; activation errors surface when applied", err)
	}
	if changed := rm.applyPendingModes(); len(changed) != 0 {
		t.Fatalf("a failed switch was reported as a change: %v", changed)
	}
	if r.CurrentMode() != "a" || r.Instance().ID() != "a" {
		t.Fatalf("mode %q after a failed switch, want a kept", r.CurrentMode())
	}
	if r.pending.Load() != nil {
		t.Fatal("a failed request stays pending and would be retried every frame")
	}
}

func TestReleasedRegionsApplyInlineAgain(t *testing.T) {
	rm, r := handoffFixture(t)
	rm.acquireForLoop()
	rm.releaseFromLoop()
	if err := rm.SetMode("r", "c"); err != nil {
		t.Fatal(err)
	}
	if r.CurrentMode() != "c" {
		t.Fatalf("mode = %q, want c applied inline after release", r.CurrentMode())
	}
}

// instanceRenderer touches what a real renderer touches: the instance and the
// surface. Under -race any mode change made off the render goroutine shows up.
type instanceRenderer struct {
	mu    sync.Mutex
	seen  []string
	inner func(*Region)
}

func (ir *instanceRenderer) Render(r *Region) error {
	if in := r.Instance(); in != nil {
		_ = in.BuildView()
		ir.mu.Lock()
		ir.seen = append(ir.seen, in.ID())
		ir.mu.Unlock()
	}
	r.Surface().DrawRect(image.Rect(0, 0, 1, 1), red)
	if ir.inner != nil {
		ir.inner(r)
	}
	return nil
}

func (ir *instanceRenderer) rendered(id string) bool {
	ir.mu.Lock()
	defer ir.mu.Unlock()
	for _, s := range ir.seen {
		if s == id {
			return true
		}
	}
	return false
}

func runLoop(t *testing.T, rl *RenderLoop) (stop func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { rl.Run(); close(done) }()
	return func() {
		rl.Stop()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not return")
		}
	}
}

func TestConcurrentModeChangesDuringRunAreRaceFree(t *testing.T) {
	rm, r := handoffFixture(t)
	ir := &instanceRenderer{}
	rl := NewRenderLoop(rm, nil, nil, WithRenderer(ir), WithTickInterval(2*time.Millisecond))
	stop := runLoop(t, rl)

	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				switch (g + i) % 3 {
				case 0:
					_ = rm.SetMode("r", "b")
				case 1:
					_, _ = rm.Next(0)
				case 2:
					_ = r.CurrentMode()
				}
			}
		}(g)
	}
	wg.Wait()
	_ = rm.SetMode("r", "c")
	waitFor(t, func() bool { return r.CurrentMode() == "c" && ir.rendered("c") }, "the final request to be applied and drawn")
	stop()
}

func TestWakeAppliesAChangePromptlyDespiteASlowInterval(t *testing.T) {
	for name, opts := range map[string][]RenderLoopOption{
		"per-region": {WithTickRateResolver(mapResolver{"a": 10 * time.Second, "b": 10 * time.Second})},
		"global":     {WithTickInterval(time.Hour)},
	} {
		t.Run(name, func(t *testing.T) {
			rm, _ := handoffFixture(t)
			ir := &instanceRenderer{}
			rl := NewRenderLoop(rm, nil, nil, append([]RenderLoopOption{WithRenderer(ir)}, opts...)...)
			stop := runLoop(t, rl)
			defer stop()
			waitFor(t, func() bool { return ir.rendered("a") }, "the first frame")

			start := time.Now()
			if err := rm.SetMode("r", "b"); err != nil {
				t.Fatal(err)
			}
			waitFor(t, func() bool { return ir.rendered("b") }, "b to be drawn")
			if took := time.Since(start); took > 2*time.Second {
				t.Fatalf("switch took %v; the loop slept through the request", took)
			}
		})
	}
}

// A mode advancing its own region from inside its render (the cycle mode does
// this) runs on the render goroutine. That must not deadlock waiting for
// itself, and must not swap the instance mid-render.
func TestModeChangeRequestedFromInsideARenderDoesNotDeadlock(t *testing.T) {
	rm, r := handoffFixture(t)
	var once sync.Once
	ir := &instanceRenderer{}
	ir.inner = func(reg *Region) {
		once.Do(func() {
			before := reg.Instance()
			if _, err := rm.Next(0); err != nil {
				t.Errorf("Next from inside render: %v", err)
			}
			if reg.Instance() != before {
				t.Error("the instance was swapped in the middle of its own render")
			}
		})
	}
	rl := NewRenderLoop(rm, nil, nil, WithRenderer(ir), WithTickInterval(time.Hour))
	stop := runLoop(t, rl)
	waitFor(t, func() bool { return r.CurrentMode() == "b" && ir.rendered("b") }, "the self-requested switch")
	stop()
}

func TestRunHandsRegionsBackWhenItStops(t *testing.T) {
	rm, r := handoffFixture(t)
	rl := NewRenderLoop(rm, nil, nil, WithRenderer(&instanceRenderer{}), WithTickInterval(time.Hour))
	stop := runLoop(t, rl)
	stop()
	if err := rm.SetMode("r", "c"); err != nil {
		t.Fatal(err)
	}
	if r.CurrentMode() != "c" {
		t.Fatalf("mode = %q; after Run returns, changes must apply inline again", r.CurrentMode())
	}
}
