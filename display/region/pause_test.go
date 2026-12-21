package region

import (
	"image"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/hardware/input"
)

// pauseDispatcher pauses or resumes the loop from the render goroutine, as
// the input dispatcher does: a long press toggles pause, anything else
// resumes.
type pauseDispatcher struct{}

func (pauseDispatcher) Dispatch(_ *Region, g input.Gesture, lc LoopControl) {
	if g.Kind == input.LongPress {
		lc.TogglePause()
		return
	}
	lc.Resume()
}

func TestTogglePauseHoldsEveryClockAndResumeReleasesThem(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	if !rl.TogglePause() {
		t.Fatal("TogglePause from running did not pause")
	}
	for _, r := range rm.Regions() {
		if !r.Clock().Held() {
			t.Fatalf("region %s clock not held while paused", r.Name())
		}
	}
	if rl.TogglePause() {
		t.Fatal("TogglePause from paused did not resume")
	}
	for _, r := range rm.Regions() {
		if r.Clock().Held() {
			t.Fatalf("region %s clock still held after resume", r.Name())
		}
	}
	rl.Resume() // running: no-op
	if rl.paused {
		t.Fatal("Resume paused a running loop")
	}
}

func TestRequestResumeResumesOnTheNextPass(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	rl.TogglePause()
	rl.applyPending()
	if !rl.paused {
		t.Fatal("a pass with nothing queued resumed the loop")
	}
	rm.RequestResume()
	rl.applyPending()
	if rl.paused {
		t.Fatal("RequestResume did not resume the loop")
	}
}

func TestQueuedModeSwitchResumes(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	r, _ := rm.Region(0)
	r.SetModeFactory(factoryOf(nil, &stubInstance{id: "x"}))
	rm.acquireForLoop()
	defer rm.releaseFromLoop()
	rl.TogglePause()
	rm.controlMu.Lock()
	rm.queueLocked(r, &switchReq{mode: "x", cause: modeapi.CauseConsole})
	rm.controlMu.Unlock()
	rl.applyPending()
	if rl.paused {
		t.Fatal("a queued mode switch did not resume the loop")
	}
}

func TestPausedLoopStopsRenderingAndResumesOnAction(t *testing.T) {
	rl, _, _, _ := loopFixture(t)
	rr := &recordingRenderer{}
	events := make(chan input.Gesture, 4)
	rl.events = events
	rl.Apply(WithRenderer(rr), WithInputDispatcher(pauseDispatcher{}), WithTickRateResolver(mapResolver{"": 5 * time.Millisecond}))
	done := make(chan struct{})
	go func() { rl.Run(); close(done) }()
	defer func() { rl.Stop(); <-done }()

	waitFor(t, func() bool { return rr.count("a") > 2 }, "the loop to render")
	events <- input.Gesture{Input: input.OK, Kind: input.LongPress}
	time.Sleep(30 * time.Millisecond) // let the pause land
	paused := rr.count("a")
	time.Sleep(60 * time.Millisecond)
	if got := rr.count("a"); got != paused {
		t.Fatalf("rendered %d more frames while paused", got-paused)
	}

	events <- input.Gesture{Input: input.OK, Kind: input.Press}
	waitFor(t, func() bool { return rr.count("a") > paused }, "an action to resume rendering")
}

func TestStepOnLoopMatchesNextAndPrev(t *testing.T) {
	rm := newManager(t, 10, 10)
	_ = rm.Allocate(RegionSpec{Name: "r", Bounds: image.Rect(0, 0, 10, 10), Modes: []string{"a", "b", "c"}})
	r, _ := rm.Region(0)
	r.SetModeFactory(factoryOf(nil, &stubInstance{id: "a"}, &stubInstance{id: "b"}, &stubInstance{id: "c"}))
	rl := NewRenderLoop(rm, nil, nil)

	for _, step := range []struct {
		delta int
		want  string
	}{{+1, "a"}, {+1, "b"}, {+1, "c"}, {+1, "a"}, {-1, "c"}, {-1, "b"}} {
		if err := rl.StepOnLoop(r, step.delta, modeapi.CauseInput); err != nil {
			t.Fatal(err)
		}
		if got := r.CurrentMode(); got != step.want {
			t.Fatalf("after step %+d: mode %q, want %q", step.delta, got, step.want)
		}
	}
}
