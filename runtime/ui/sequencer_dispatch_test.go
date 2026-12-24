package ui

import (
	"slices"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// interceptingSequencer is a modeapi.Sequencer that takes the one action in
// takes, and records what it took.
type interceptingSequencer struct {
	takes action.ID
	took  []action.ID
}

func (s *interceptingSequencer) Tick(time.Time) {}

func (s *interceptingSequencer) Intercept(id action.ID) bool {
	if id != s.takes {
		return false
	}
	s.took = append(s.took, id)
	return true
}

// A region's sequencer sees an action before the mode: an action it takes
// reaches no one else, even one the mode does not advertise, and any other
// still reaches the mode.
func TestDispatchOffersActionsToTheSequencerFirst(t *testing.T) {
	seq := &interceptingSequencer{takes: "first"}
	inst := &actorInstance{id: dispatchMode}
	r := regionShowingWith("main", inst, func(env modeapi.Env) { env.Sequence(seq) })
	d := NewRegionInputDispatcher(bindings{
		{Input: input.OK, Gesture: input.Press}:    inputbindings.ActiveTarget("first"),
		{Input: input.Up, Gesture: input.Press}:    inputbindings.ActiveTarget("second"),
		{Input: input.Down, Gesture: input.Press}:  inputbindings.ModeTarget(dispatchMode, "first"),
		{Input: input.Left, Gesture: input.Press}:  inputbindings.SlotTarget(0),
		{Input: input.Right, Gesture: input.Press}: inputbindings.ActiveTarget("unadvertised"),
	})
	lc := &recordingLoop{}

	d.Dispatch(r, press(input.OK), lc)
	d.Dispatch(r, press(input.Down), lc)
	d.Dispatch(r, press(input.Left), lc)
	if len(inst.invoked) != 0 {
		t.Fatalf("the mode was invoked with %v, but the sequencer takes first", inst.invoked)
	}
	if len(seq.took) != 3 {
		t.Fatalf("the sequencer took %v, want first by active, mode and slot targets", seq.took)
	}

	d.Dispatch(r, press(input.Up), lc)
	if !slices.Equal(inst.invoked, []action.ID{"second"}) {
		t.Fatalf("the mode was invoked with %v, want the action the sequencer left", inst.invoked)
	}

	seq.takes = "unadvertised"
	d.Dispatch(r, press(input.Right), lc)
	if len(inst.invoked) != 1 || len(seq.took) != 4 {
		t.Fatalf("an action the mode does not advertise: mode %v, sequencer %v; want the sequencer to take it", inst.invoked, seq.took)
	}
}

// A region with no sequencer, or one that is not an interceptor, dispatches
// as before.
func TestDispatchWithoutAnInterceptingSequencer(t *testing.T) {
	inst := &actorInstance{id: dispatchMode}
	r := regionShowingWith("main", inst, func(env modeapi.Env) { env.Sequence(plainSequencer{}) })
	d := NewRegionInputDispatcher(bindings{{Input: input.OK, Gesture: input.Press}: inputbindings.ActiveTarget("first")})
	d.Dispatch(r, press(input.OK), &recordingLoop{})
	if !slices.Equal(inst.invoked, []action.ID{"first"}) {
		t.Fatalf("the mode was invoked with %v, want first", inst.invoked)
	}
}

// plainSequencer is a modeapi.Sequencer that is not an ActionInterceptor.
type plainSequencer struct{}

func (plainSequencer) Tick(time.Time) {}
