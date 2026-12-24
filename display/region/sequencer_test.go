package region

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// countingSequencer is a modeapi.Sequencer that counts its ticks.
type countingSequencer struct{ ticks atomic.Int32 }

func (s *countingSequencer) Tick(time.Time) { s.ticks.Add(1) }

// A sequencer lasts while the region changes mode on its own account
// (CauseMode) and is dropped by any other switch. A switch that fails changes
// nothing, so it keeps the sequencer.
func TestSequencerSurvivesOnlyItsOwnSwitches(t *testing.T) {
	rm, r := handoffFixture(t)
	seq := &countingSequencer{}
	rm.SetSequencer(0, seq)
	if rm.Sequencer(0) != modeapi.Sequencer(seq) {
		t.Fatal("SetSequencer did not install the sequencer")
	}

	if err := rm.Request(0, "b", modeapi.CauseMode); err != nil {
		t.Fatal(err)
	}
	if r.CurrentMode() != "b" || r.Sequencer() != modeapi.Sequencer(seq) {
		t.Fatalf("after its own switch: mode %q, sequencer %v; want b with the sequencer kept", r.CurrentMode(), r.Sequencer())
	}

	if err := rm.SetMode("r", "bad"); !IsSwitchError(err, modeapi.ErrActivate) {
		t.Fatalf("switch to bad = %v, want ErrActivate", err)
	}
	if r.Sequencer() != modeapi.Sequencer(seq) {
		t.Fatal("a switch that failed took the sequencer")
	}

	if err := rm.SetMode("r", "c"); err != nil {
		t.Fatal(err)
	}
	if r.Sequencer() != nil {
		t.Fatal("a console switch left the sequencer in place")
	}
}

// A mode installs a sequencer from its factory or Activate through Env.Sequence,
// and the switch that replaces the mode drops it again.
func TestModeInstallsASequencerThroughEnv(t *testing.T) {
	rm, r := handoffFixture(t)
	seq := &countingSequencer{}
	byID := map[string]modeapi.ModeInstance{"a": &stubInstance{id: "a"}, "b": &stubInstance{id: "b"}, "c": &stubInstance{id: "c"}}
	r.SetModeFactory(func(id modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		if id == "b" {
			env.Sequence(seq)
		}
		in, ok := byID[string(id)]
		return in, ok
	})

	if err := rm.SetMode("r", "b"); err != nil {
		t.Fatal(err)
	}
	if r.Sequencer() != modeapi.Sequencer(seq) {
		t.Fatal("the sequencer a mode installed was dropped by the switch that activated it")
	}
	if err := rm.SetMode("r", "c"); err != nil {
		t.Fatal(err)
	}
	if r.Sequencer() != nil {
		t.Fatal("the sequencer outlived a switch that was not its own")
	}
}

// The loop ticks a region's sequencer once per frame, whatever mode it shows.
func TestRenderLoopTicksTheSequencer(t *testing.T) {
	rm, _ := handoffFixture(t)
	seq := &countingSequencer{}
	rm.SetSequencer(0, seq)
	rl := NewRenderLoop(rm, nil, nil, WithRenderer(&instanceRenderer{}), WithTickInterval(2*time.Millisecond))
	stop := runLoop(t, rl)
	defer stop()
	waitFor(t, func() bool { return seq.ticks.Load() >= 3 }, "the sequencer to be ticked")
}

// Request queues while a loop owns the regions, so a sequencer may call it
// from the render goroutine; the region reports the pending mode as its
// target, and the switch keeps the sequencer.
func TestRequestQueuesWhileTheLoopOwnsTheRegions(t *testing.T) {
	rm, r := handoffFixture(t)
	seq := &countingSequencer{}
	rm.SetSequencer(0, seq)
	rm.acquireForLoop()

	if err := rm.Request(0, " B ", modeapi.CauseMode); err != nil {
		t.Fatal(err)
	}
	if r.CurrentMode() != "a" {
		t.Fatalf("a queued request changed the mode to %q before the loop applied it", r.CurrentMode())
	}
	if got := rm.TargetMode(0); got != "b" {
		t.Fatalf("TargetMode = %q, want the pending b", got)
	}

	if changed := rm.applyPendingModes(); len(changed) != 1 {
		t.Fatalf("applyPendingModes changed %v", changed)
	}
	if r.CurrentMode() != "b" || r.Sequencer() != modeapi.Sequencer(seq) {
		t.Fatalf("after apply: mode %q, sequencer %v; want b with the sequencer kept", r.CurrentMode(), r.Sequencer())
	}

	if err := rm.Request(0, "nonesuch", modeapi.CauseMode); !IsSwitchError(err, modeapi.ErrNotAllowed) {
		t.Fatalf("a mode the region may not show = %v, want ErrNotAllowed", err)
	}
	if err := rm.Request(9, "a", modeapi.CauseMode); err == nil {
		t.Fatal("a request for a region that does not exist succeeded")
	}
}
