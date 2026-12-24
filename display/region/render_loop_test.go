package region

import (
	"errors"
	"image"
	"sync"
	"testing"
	"time"

	"github.com/databeast/cyberhud/hardware/input"
)

type recordingRenderer struct {
	mu    sync.Mutex
	seen  []string
	panic map[string]bool
	err   map[string]error
}

func (r *recordingRenderer) Render(reg *Region, _ LoopControl) error {
	r.mu.Lock()
	r.seen = append(r.seen, reg.Name())
	p := r.panic[reg.Name()]
	e := r.err[reg.Name()]
	r.mu.Unlock()
	if p {
		panic("render boom")
	}
	return e
}

func (r *recordingRenderer) names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.seen...)
}

func (r *recordingRenderer) count(name string) int {
	n := 0
	for _, s := range r.names() {
		if s == name {
			n++
		}
	}
	return n
}

type mapResolver map[string]time.Duration

func (m mapResolver) TickInterval(mode string, _ bool) time.Duration {
	if d, ok := m[mode]; ok {
		return d
	}
	return time.Second
}

type recordingDispatcher struct {
	got []struct {
		region string
		ev     input.Gesture
	}
}

func (d *recordingDispatcher) Dispatch(r *Region, ev input.Gesture, _ LoopControl) {
	d.got = append(d.got, struct {
		region string
		ev     input.Gesture
	}{r.Name(), ev})
}

// loopFixture builds a two-region manager with one flush target per region.
func loopFixture(t *testing.T) (*RenderLoop, *RegionManager, *fakeTarget, *fakeTarget) {
	t.Helper()
	quietLogs(t)
	vd, _ := NewVirtualDisplay(image.Rect(0, 0, 20, 10))
	rm := NewRegionManager(vd)
	if err := rm.AllocateLayout(RegionLayout{Specs: []RegionSpec{
		{Name: "a", Bounds: image.Rect(0, 0, 10, 10)},
		{Name: "b", Bounds: image.Rect(10, 0, 20, 10)},
	}}); err != nil {
		t.Fatal(err)
	}
	ta, tb := &fakeTarget{name: "a"}, &fakeTarget{name: "b"}
	fp := NewFlushPath(vd, []ScreenPosition{
		{Index: 0, Name: "a", Bounds: image.Rect(0, 0, 10, 10), Target: ta},
		{Index: 1, Name: "b", Bounds: image.Rect(10, 0, 20, 10), Target: tb},
	})
	return NewRenderLoop(rm, fp, nil), rm, ta, tb
}

func TestRenderFrameRendersEveryRegionInOrderAndSurvivesFailures(t *testing.T) {
	rl, _, _, _ := loopFixture(t)
	rr := &recordingRenderer{
		panic: map[string]bool{"a": true},
		err:   map[string]error{"b": errors.New("nope")},
	}
	rl.Apply(WithRenderer(rr))

	rl.renderFrame() // must not propagate the panic from "a"

	if got := rr.names(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("rendered %v, want [a b] even though a panicked", got)
	}
}

func TestRenderFrameAndDueRegionsWithoutRendererDoNothing(t *testing.T) {
	rl, _, _, _ := loopFixture(t)
	rl.renderFrame()
	rl.regionTickers = []*PerRegionTicker{{region: nil, interval: time.Millisecond}}
	rl.renderDueRegions(time.Now().Add(time.Hour)) // nil region would panic if it were rendered
}

func TestFlushWithNilFlushPathAndWithFailingTarget(t *testing.T) {
	rl, _, ta, _ := loopFixture(t)
	ta.err = errTarget
	rl.flush() // logs, does not panic
	if ta.count() != 1 {
		t.Fatalf("target got %d frames", ta.count())
	}
	(&RenderLoop{}).flush()
}

func TestInitRegionTickersUsesResolverPerModeAndMakesFirstFrameDue(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	a, _ := rm.Region(0)
	a.UpdateMode("fast")
	rl.Apply(WithTickRateResolver(mapResolver{"fast": 50 * time.Millisecond}))

	rl.initRegionTickers()
	before := time.Now() // taken after, so any deadline not in the future of init is also not in the future of this
	ts := rl.TestRegionTickers()
	if len(ts) != 2 {
		t.Fatalf("%d tickers, want 2", len(ts))
	}
	if ts[0].Region != a || ts[0].Interval != 50*time.Millisecond {
		t.Errorf("ticker 0 = %+v", ts[0])
	}
	if ts[1].Interval != time.Second {
		t.Errorf("ticker 1 interval = %v, want the resolver's default for a mode-less region", ts[1].Interval)
	}
	for i, tk := range ts {
		if due := tk.LastFire.Add(tk.Interval); due.After(before) {
			t.Errorf("ticker %d first deadline %v is in the future of %v", i, due, before)
		}
	}
}

func TestRenderDueRegionsOnlyRendersElapsedDeadlinesAndAdvancesThem(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	rr := &recordingRenderer{}
	rl.Apply(WithRenderer(rr))
	a, _ := rm.Region(0)
	b, _ := rm.Region(1)
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	rl.TestSetRegionTickers([]TestPerRegionTicker{
		{Region: a, Interval: 100 * time.Millisecond, LastFire: now.Add(-100 * time.Millisecond)}, // due exactly now
		{Region: b, Interval: 100 * time.Millisecond, LastFire: now.Add(-99 * time.Millisecond)},  // 1ms early
	})

	rl.renderDueRegions(now)

	if rr.count("a") != 1 || rr.count("b") != 0 {
		t.Fatalf("rendered %v, want only a (a deadline equal to now is due)", rr.names())
	}
	ts := rl.TestRegionTickers()
	if !ts[0].LastFire.Equal(now) {
		t.Errorf("a.lastFire = %v, want %v", ts[0].LastFire, now)
	}
	if !ts[1].LastFire.Equal(now.Add(-99 * time.Millisecond)) {
		t.Errorf("b was not rendered but its deadline moved to %v", ts[1].LastFire)
	}
}

func TestRenderDueRegionsAdvancesDeadlineEvenWhenRenderFails(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	rl.Apply(WithRenderer(&recordingRenderer{panic: map[string]bool{"a": true}}))
	a, _ := rm.Region(0)
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	rl.TestSetRegionTickers([]TestPerRegionTicker{{Region: a, Interval: time.Second, LastFire: now.Add(-time.Second)}})

	rl.renderDueRegions(now)

	if got := rl.TestRegionTickers()[0].LastFire; !got.Equal(now) {
		t.Fatalf("lastFire = %v after a panicking render, want it advanced to %v", got, now)
	}
}

// A render that overruns its interval (or a stalled loop) leaves the deadline
// far in the past. Advancing by exactly one interval per cycle would then make
// the loop render that region back-to-back, with no sleep, until it had paid
// off every missed frame. After rendering at `now` the region must not be
// immediately due again.
func TestRenderDueRegionsDoesNotBurstToCatchUpMissedFrames(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	rr := &recordingRenderer{}
	rl.Apply(WithRenderer(rr))
	a, _ := rm.Region(0)
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	interval := 50 * time.Millisecond
	rl.TestSetRegionTickers([]TestPerRegionTicker{{Region: a, Interval: interval, LastFire: now.Add(-10 * time.Second)}})

	rl.renderDueRegions(now)
	rl.renderDueRegions(now) // same instant: nothing is owed a second frame

	if got := rr.count("a"); got != 1 {
		t.Fatalf("region rendered %d times at one instant, want 1 (no catch-up burst)", got)
	}
}

func TestMinSleepDuration(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	a, _ := rm.Region(0)
	b, _ := rm.Region(1)

	rl.tick = 777 * time.Millisecond
	if got := rl.minSleepDuration(); got != 777*time.Millisecond {
		t.Fatalf("no tickers: %v, want the global tick", got)
	}

	now := time.Now()
	rl.TestSetRegionTickers([]TestPerRegionTicker{
		{Region: a, Interval: 10 * time.Second, LastFire: now},
		{Region: b, Interval: 200 * time.Millisecond, LastFire: now},
	})
	if got := rl.minSleepDuration(); got <= 0 || got > 200*time.Millisecond {
		t.Fatalf("earliest deadline ~200ms away, got %v", got)
	}

	rl.TestSetRegionTicker(0, time.Second, now.Add(-time.Minute))
	if got := rl.minSleepDuration(); got != 0 {
		t.Fatalf("an overdue region must give 0, got %v", got)
	}
}

func TestRederiveTickIntervalsFollowsModeChanges(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	a, _ := rm.Region(0)
	rl.Apply(WithTickRateResolver(mapResolver{"slow": 5 * time.Second, "fast": 20 * time.Millisecond}))
	rl.initRegionTickers()

	a.UpdateMode("fast")
	rl.rederiveTickIntervals()
	if got := rl.TestRegionTickers()[0].Interval; got != 20*time.Millisecond {
		t.Fatalf("interval = %v after switching to fast", got)
	}
	a.UpdateMode("slow")
	rl.rederiveTickIntervals()
	if got := rl.TestRegionTickers()[0].Interval; got != 5*time.Second {
		t.Fatalf("interval = %v after switching to slow", got)
	}
}

func TestProcessInputDispatchesOnlyToFocusedRegionAndDrains(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	ch := make(chan input.Gesture, 8)
	rl.events = ch
	d := &recordingDispatcher{}
	rl.Apply(WithInputDispatcher(d))
	_ = rm.SetInputFocus("b")

	ch <- input.Gesture{Input: input.OK, Kind: input.Press}
	ch <- input.Gesture{Input: input.OK, Kind: input.LongPress}
	rl.processInput()

	if len(d.got) != 2 || d.got[0].region != "b" || d.got[1].region != "b" {
		t.Fatalf("dispatched %+v, want two gestures to b", d.got)
	}
	if d.got[0].ev.Kind != input.Press || d.got[1].ev.Kind != input.LongPress {
		t.Errorf("gestures delivered out of order: %+v", d.got)
	}
	if len(ch) != 0 {
		t.Errorf("%d events left undrained", len(ch))
	}
}

func TestProcessInputDrainsWithoutDispatchWhenNoRegionHasFocus(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	for _, r := range rm.Regions() {
		r.SetInputFocus(false)
	}
	ch := make(chan input.Gesture, 4)
	rl.events = ch
	d := &recordingDispatcher{}
	rl.Apply(WithInputDispatcher(d))
	ch <- input.Gesture{}
	ch <- input.Gesture{}

	rl.processInput()

	if len(d.got) != 0 {
		t.Fatal("events were dispatched with no focused region")
	}
	if len(ch) != 0 {
		t.Fatal("stale events were left queued; they would fire later on a newly focused region")
	}
}

func TestProcessInputToleratesNilChannelNilDispatcherAndClosedChannel(t *testing.T) {
	rl, _, _, _ := loopFixture(t)
	rl.processInput() // nil events

	ch := make(chan input.Gesture, 2)
	rl.events = ch
	ch <- input.Gesture{}
	rl.processInput() // nil dispatcher: drains, no panic
	if len(ch) != 0 {
		t.Error("events not drained with no dispatcher")
	}

	close(ch)
	rl.processInput() // closed channel returns instead of spinning
}

func TestRunRendersAndFlushesOneFrameThenHonoursEarlyStop(t *testing.T) {
	for name, withResolver := range map[string]bool{"global ticker": false, "per-region": true} {
		t.Run(name, func(t *testing.T) {
			rl, _, ta, tb := loopFixture(t)
			rr := &recordingRenderer{}
			rl.Apply(WithRenderer(rr), WithTickInterval(time.Hour))
			if withResolver {
				rl.Apply(WithTickRateResolver(mapResolver{}))
			}
			rl.Stop() // already stopped before Run

			done := make(chan struct{})
			go func() { rl.Run(); close(done) }()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("Run did not return after Stop")
			}

			if rr.count("a") != 1 || rr.count("b") != 1 {
				t.Errorf("first frame rendered %v, want each region exactly once", rr.names())
			}
			if ta.count() != 1 || tb.count() != 1 {
				t.Errorf("first frame flushed a=%d b=%d, want 1 each", ta.count(), tb.count())
			}
		})
	}
}

func TestRunGlobalTickerKeepsRenderingUntilStopped(t *testing.T) {
	rl, _, ta, _ := loopFixture(t)
	rr := &recordingRenderer{}
	rl.Apply(WithRenderer(rr), WithTickInterval(5*time.Millisecond))

	done := make(chan struct{})
	go func() { rl.Run(); close(done) }()
	waitFor(t, func() bool { return rr.count("a") >= 3 }, "three frames")
	rl.Stop()
	<-done

	// Nothing drew, so every frame was identical: only the first reaches the
	// panel.
	if got := ta.count(); got != 1 {
		t.Fatalf("panel received %d identical frames, want 1", got)
	}
}

func TestRunPerRegionRendersFastRegionMoreOftenThanSlowOne(t *testing.T) {
	rl, rm, _, _ := loopFixture(t)
	a, _ := rm.Region(0)
	b, _ := rm.Region(1)
	a.UpdateMode("fast")
	b.UpdateMode("slow")
	rr := &recordingRenderer{}
	rl.Apply(WithRenderer(rr), WithTickRateResolver(mapResolver{"fast": 5 * time.Millisecond, "slow": time.Hour}))

	done := make(chan struct{})
	go func() { rl.Run(); close(done) }()
	waitFor(t, func() bool { return rr.count("a") >= 4 }, "four fast frames")
	rl.Stop()
	<-done

	if got := rr.count("b"); got != 1 {
		t.Fatalf("slow region rendered %d times, want only its initial frame", got)
	}
}

func waitFor(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}
