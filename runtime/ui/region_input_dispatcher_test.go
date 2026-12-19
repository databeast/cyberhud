package ui

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/hardware/input"
)

// --- Helpers for input dispatcher tests ---

// mockHandler is a test action handler that records calls and returns a fixed result.
type mockHandler struct {
	calls  []modeapi.Action
	result modeapi.Result
}

func (h *mockHandler) HandleAction(act modeapi.Action) modeapi.Result {
	h.calls = append(h.calls, act)
	return h.result
}

// mockInstance implements modeapi.ModeInstance for dispatcher tests.
type mockInstance struct {
	id      string
	handler modeapi.Handler
}

func (m *mockInstance) ID() string                     { return m.id }
func (m *mockInstance) Activate()                      {}
func (m *mockInstance) Deactivate()                    {}
func (m *mockInstance) ActionHandler() modeapi.Handler { return m.handler }
func (m *mockInstance) BuildView() style.ViewData {
	return style.ViewData{}
}

// recordingLoop is a LoopControl that records the switches asked of it.
type recordingLoop struct {
	switches []modeapi.ModeID
}

func (l *recordingLoop) SwitchOnLoop(_ *region.Region, mode modeapi.ModeID, _ modeapi.SwitchCause) error {
	l.switches = append(l.switches, mode)
	return nil
}

func (l *recordingLoop) ForceOnLoop(r *region.Region, mode modeapi.ModeID, cause modeapi.SwitchCause) error {
	return l.SwitchOnLoop(r, mode, cause)
}

// regionShowing is a region of its own RegionManager, switched to inst.
func regionShowing(name string, inst modeapi.ModeInstance) *region.Region {
	vd, err := region.NewVirtualDisplay(image.Rect(0, 0, 128, 128))
	if err != nil {
		panic(err)
	}
	rm, err := region.NewRegionManagerWithScreens(vd, nil)
	if err != nil {
		panic(err)
	}
	rm.SetModeValidator(func(string) bool { return true })
	if err := rm.Allocate(region.RegionSpec{Name: name, Bounds: vd.Bounds(), DefaultMode: inst.ID()}); err != nil {
		panic(err)
	}
	rm.SetModeFactory(func(modeapi.ModeID, modeapi.Env) (modeapi.ModeInstance, bool) { return inst, true })
	// No render loop runs, so the switch applies now.
	if _, err := rm.Switch(name, modeapi.ModeID(inst.ID()), modeapi.CauseBootstrap); err != nil {
		panic(err)
	}
	r, _ := rm.RegionByName(name)
	r.SetInputFocus(true)
	return r
}

// inputDispatchTestRegionWithInstance creates a Region with a mock ModeInstance.
func inputDispatchTestRegionWithInstance(name string, handler modeapi.Handler) *region.Region {
	return regionShowing(name, &mockInstance{id: "test-mode", handler: handler})
}

// inputDispatchTestRegionNoInstance creates a Region with no active instance (Instance() returns nil).
func inputDispatchTestRegionNoInstance(name string) *region.Region {
	bounds := image.Rect(0, 0, 128, 128)
	surf := surface.New(bounds)
	r := region.NewRegion(name, bounds, surf)
	// No ModeFactory, no SetMode → Instance() returns nil.
	r.SetInputFocus(true)
	return r
}

// recordingMapper returns an InputMapper that records calls and returns the given action.
func recordingMapper(returnAction modeapi.Action) (InputMapper, *[]input.Event) {
	var calls []input.Event
	mapper := func(ev input.Event) modeapi.Action {
		calls = append(calls, ev)
		return returnAction
	}
	return mapper, &calls
}

// --- Tests: Press events map to actions and invoke HandleAction (Req 10.1) ---

func TestRegionInputDispatcher_PressEvent_InvokesHandleAction(t *testing.T) {
	// A press event that maps to a valid action should reach the instance's handler.
	handler := &mockHandler{result: modeapi.Result{}}
	mapper, mapperCalls := recordingMapper(modeapi.Up)

	dispatcher := NewRegionInputDispatcher(mapper)
	r := inputDispatchTestRegionWithInstance("main", handler)

	ev := input.Event{Key: input.JoyUp, Type: input.Press}
	dispatcher.Dispatch(r, ev, &recordingLoop{})

	// The mapper should have been called with the event.
	if len(*mapperCalls) != 1 {
		t.Fatalf("expected mapper called once, got %d calls", len(*mapperCalls))
	}
	if (*mapperCalls)[0] != ev {
		t.Fatalf("mapper received %v, want %v", (*mapperCalls)[0], ev)
	}

	// The handler should have been invoked.
	if len(handler.calls) != 1 {
		t.Fatalf("expected handler called once, got %d calls", len(handler.calls))
	}
	if handler.calls[0] != modeapi.Up {
		t.Fatalf("handler received %v, want %v", handler.calls[0], modeapi.Up)
	}
}

func TestRegionInputDispatcher_PressEvent_MapsToDifferentActions(t *testing.T) {
	// Verify that different mapped actions are dispatched correctly.
	actions := []modeapi.Action{modeapi.Up, modeapi.Down, modeapi.Primary, modeapi.Secondary}

	for _, act := range actions {
		t.Run(act.String(), func(t *testing.T) {
			handler := &mockHandler{result: modeapi.Result{}}
			mapper, _ := recordingMapper(act)
			dispatcher := NewRegionInputDispatcher(mapper)

			r := inputDispatchTestRegionWithInstance("test", handler)

			ev := input.Event{Key: input.Key1, Type: input.Press}
			dispatcher.Dispatch(r, ev, &recordingLoop{})

			if len(handler.calls) != 1 {
				t.Fatalf("expected handler called once, got %d calls", len(handler.calls))
			}
			if handler.calls[0] != act {
				t.Fatalf("handler received %v, want %v", handler.calls[0], act)
			}
		})
	}
}

// --- Tests: Release/hold events are discarded (Req 10.6 symmetry) ---

func TestRegionInputDispatcher_ReleaseEvent_Discarded(t *testing.T) {
	// Release events should be filtered without calling the mapper.
	handler := &mockHandler{result: modeapi.Result{}}
	mapper, mapperCalls := recordingMapper(modeapi.Up)

	dispatcher := NewRegionInputDispatcher(mapper)
	r := inputDispatchTestRegionWithInstance("main", handler)

	ev := input.Event{Key: input.JoyUp, Type: input.Release}
	dispatcher.Dispatch(r, ev, &recordingLoop{})

	// The mapper should NOT have been called.
	if len(*mapperCalls) != 0 {
		t.Fatalf("expected mapper not called for release event, got %d calls", len(*mapperCalls))
	}
	// The handler should NOT have been called.
	if len(handler.calls) != 0 {
		t.Fatalf("expected handler not called for release event, got %d calls", len(handler.calls))
	}
}

func TestRegionInputDispatcher_NonPressEventTypes_AllDiscarded(t *testing.T) {
	// Any event type that is not Press should be discarded.
	handler := &mockHandler{result: modeapi.Result{}}
	mapper, mapperCalls := recordingMapper(modeapi.Down)

	dispatcher := NewRegionInputDispatcher(mapper)
	r := inputDispatchTestRegionWithInstance("main", handler)

	nonPressTypes := []input.EventType{input.Release, input.EventType(2), input.EventType(99)}
	for _, evType := range nonPressTypes {
		ev := input.Event{Key: input.Key1, Type: evType}
		dispatcher.Dispatch(r, ev, &recordingLoop{})
	}

	if len(*mapperCalls) != 0 {
		t.Fatalf("expected mapper not called for non-press events, got %d calls", len(*mapperCalls))
	}
	if len(handler.calls) != 0 {
		t.Fatalf("expected handler not called for non-press events, got %d calls", len(handler.calls))
	}
}

// --- Tests: No-action mapping results in no dispatch (Req 10.2 precondition) ---

func TestRegionInputDispatcher_NoActionMapping_NoDispatch(t *testing.T) {
	// When the mapper returns modeapi.None, HandleAction should not be invoked.
	handler := &mockHandler{result: modeapi.Result{}}
	mapper, mapperCalls := recordingMapper(modeapi.None)

	dispatcher := NewRegionInputDispatcher(mapper)
	r := inputDispatchTestRegionWithInstance("main", handler)

	ev := input.Event{Key: input.Key3, Type: input.Press}
	dispatcher.Dispatch(r, ev, &recordingLoop{})

	// Mapper is called (to determine the action) ...
	if len(*mapperCalls) != 1 {
		t.Fatalf("expected mapper called once, got %d calls", len(*mapperCalls))
	}
	// ... but handler should not be called since action is None.
	if len(handler.calls) != 0 {
		t.Fatalf("expected handler not called for None action, got %d calls", len(handler.calls))
	}
}

func TestRegionInputDispatcher_NilMapper_NoDispatch(t *testing.T) {
	// When inputMapper is nil, the event maps to modeapi.None and is discarded.
	handler := &mockHandler{result: modeapi.Result{}}
	dispatcher := NewRegionInputDispatcher(nil)

	r := inputDispatchTestRegionWithInstance("main", handler)

	ev := input.Event{Key: input.JoyDown, Type: input.Press}
	dispatcher.Dispatch(r, ev, &recordingLoop{})

	// Handler should not be called since no mapper → modeapi.None.
	if len(handler.calls) != 0 {
		t.Fatalf("expected handler not called with nil mapper, got %d calls", len(handler.calls))
	}
}

// --- Tests: Nil instance discards action without error (Req 10.6) ---

func TestRegionInputDispatcher_NilInstance_EventConsumed(t *testing.T) {
	// When Instance() returns nil, the action should be discarded silently.
	mapper, _ := recordingMapper(modeapi.Up)
	dispatcher := NewRegionInputDispatcher(mapper)

	r := inputDispatchTestRegionNoInstance("main")

	ev := input.Event{Key: input.JoyUp, Type: input.Press}

	// Should not panic even with nil instance.
	dispatcher.Dispatch(r, ev, &recordingLoop{})
}

// --- Tests: Nil ActionHandler discards action without error (Req 10.2) ---

func TestRegionInputDispatcher_NilActionHandler_EventConsumed(t *testing.T) {
	// When ActionHandler() returns nil, the action should be discarded silently.
	mapper, _ := recordingMapper(modeapi.Up)
	dispatcher := NewRegionInputDispatcher(mapper)

	// Create a region with an instance whose ActionHandler returns nil.
	r := inputDispatchTestRegionWithInstance("main", nil)

	ev := input.Event{Key: input.JoyUp, Type: input.Press}

	// Should not panic with nil handler.
	dispatcher.Dispatch(r, ev, &recordingLoop{})
}

// --- Tests: Navigate result triggers SetMode (Req 10.3) ---

func TestRegionInputDispatcher_NavigateResult_CallsSetMode(t *testing.T) {
	// When the handler returns a Navigate result, SetMode should be called
	// on the region with the target mode ID.
	handler := &mockHandler{result: modeapi.Result{Navigate: "clock"}}
	mapper, _ := recordingMapper(modeapi.Primary)
	dispatcher := NewRegionInputDispatcher(mapper)

	r := regionShowing("nav-test", &mockInstance{id: "dashboard", handler: handler})
	loop := &recordingLoop{}

	ev := input.Event{Key: input.Key1, Type: input.Press}
	dispatcher.Dispatch(r, ev, loop)

	// The loop should have been asked to switch the region to "clock".
	if len(loop.switches) != 1 || loop.switches[0] != "clock" {
		t.Fatalf("switches = %v, want [clock]", loop.switches)
	}
}

// --- Tests: CursorDelta and Dirty are handled gracefully (Req 10.4, 10.5) ---

func TestRegionInputDispatcher_CursorDeltaResult_NoExternalAction(t *testing.T) {
	// CursorDelta results should be processed without error. The instance
	// manages its own scroll state internally.
	handler := &mockHandler{result: modeapi.Result{CursorDelta: 1}}
	mapper, _ := recordingMapper(modeapi.Down)
	dispatcher := NewRegionInputDispatcher(mapper)

	r := inputDispatchTestRegionWithInstance("main", handler)

	ev := input.Event{Key: input.JoyDown, Type: input.Press}

	// Should not panic — CursorDelta is handled internally by the instance.
	dispatcher.Dispatch(r, ev, &recordingLoop{})
}

func TestRegionInputDispatcher_DirtyResult_NoExternalAction(t *testing.T) {
	// Dirty results should be processed without error. The render loop will
	// pick up changes on the next tick.
	handler := &mockHandler{result: modeapi.Result{Dirty: true}}
	mapper, _ := recordingMapper(modeapi.Primary)
	dispatcher := NewRegionInputDispatcher(mapper)

	r := inputDispatchTestRegionWithInstance("main", handler)

	ev := input.Event{Key: input.Key1, Type: input.Press}

	// Should not panic — Dirty is a no-op for the dispatcher.
	dispatcher.Dispatch(r, ev, &recordingLoop{})
}

// --- Tests: Multiple events and mixed types ---

func TestRegionInputDispatcher_MultipleEvents_IndependentDispatch(t *testing.T) {
	// Multiple press events should each be independently dispatched.
	handler := &mockHandler{result: modeapi.Result{}}
	callCount := 0
	mapper := func(ev input.Event) modeapi.Action {
		callCount++
		return modeapi.Down
	}
	dispatcher := NewRegionInputDispatcher(mapper)
	r := inputDispatchTestRegionWithInstance("main", handler)

	events := []input.Event{
		{Key: input.JoyDown, Type: input.Press},
		{Key: input.JoyDown, Type: input.Press},
		{Key: input.JoyUp, Type: input.Press},
	}

	for _, ev := range events {
		dispatcher.Dispatch(r, ev, &recordingLoop{})
	}

	if callCount != 3 {
		t.Fatalf("expected mapper called 3 times, got %d", callCount)
	}
	if len(handler.calls) != 3 {
		t.Fatalf("expected handler called 3 times, got %d", len(handler.calls))
	}
}

func TestRegionInputDispatcher_MixedEventTypes_OnlyPressDispatched(t *testing.T) {
	// A sequence of mixed event types should only dispatch press events.
	handler := &mockHandler{result: modeapi.Result{}}
	callCount := 0
	mapper := func(ev input.Event) modeapi.Action {
		callCount++
		return modeapi.Primary
	}
	dispatcher := NewRegionInputDispatcher(mapper)
	r := inputDispatchTestRegionWithInstance("main", handler)

	events := []input.Event{
		{Key: input.Key1, Type: input.Press},   // dispatched
		{Key: input.Key1, Type: input.Release}, // discarded
		{Key: input.Key2, Type: input.Press},   // dispatched
		{Key: input.Key2, Type: input.Release}, // discarded
		{Key: input.Key3, Type: input.Press},   // dispatched
	}

	for _, ev := range events {
		dispatcher.Dispatch(r, ev, &recordingLoop{})
	}

	if callCount != 3 {
		t.Fatalf("expected 3 press events dispatched, got %d", callCount)
	}
	if len(handler.calls) != 3 {
		t.Fatalf("expected handler called 3 times, got %d", len(handler.calls))
	}
}

func TestRegionInputDispatcher_AllKeys_PressEventsAccepted(t *testing.T) {
	// All defined keys should be accepted as press events.
	keys := []input.Key{
		input.Key1, input.Key2, input.Key3,
		input.JoyUp, input.JoyDown, input.JoyLeft, input.JoyRight, input.JoyPressed,
	}

	handler := &mockHandler{result: modeapi.Result{}}
	callCount := 0
	mapper := func(ev input.Event) modeapi.Action {
		callCount++
		return modeapi.Up
	}
	dispatcher := NewRegionInputDispatcher(mapper)
	r := inputDispatchTestRegionWithInstance("main", handler)

	for _, key := range keys {
		ev := input.Event{Key: key, Type: input.Press}
		dispatcher.Dispatch(r, ev, &recordingLoop{})
	}

	if callCount != len(keys) {
		t.Fatalf("expected %d mapper calls (one per key), got %d", len(keys), callCount)
	}
	if len(handler.calls) != len(keys) {
		t.Fatalf("expected %d handler calls, got %d", len(keys), len(handler.calls))
	}
}
