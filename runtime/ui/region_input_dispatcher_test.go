package ui

import (
	"image"
	"slices"
	"testing"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// dispatchMode is a catalog mode the dispatcher tests invoke actions on.
const dispatchMode = "dispatchtest"

func init() {
	catalog.Register(catalog.Definition{
		ID: dispatchMode,
		Actions: []action.Def{
			{ID: "first", Label: "First"},
			{ID: "second", Label: "Second"},
		},
	})
}

// actorInstance is a mode instance that records the actions invoked on it.
type actorInstance struct {
	id      string
	invoked []action.ID
}

func (m *actorInstance) ID() string                { return m.id }
func (m *actorInstance) Activate()                 {}
func (m *actorInstance) Deactivate()               {}
func (m *actorInstance) BuildView() style.ViewData { return style.ViewData{} }
func (m *actorInstance) Invoke(id action.ID)       { m.invoked = append(m.invoked, id) }

// recordingLoop is a LoopControl that records what it was asked to do.
type recordingLoop struct {
	switches []modeapi.ModeID
	targets  []string // the region each switch was for
	steps    []int
	toggles  int
	resumes  int
	others   map[string]*region.Region
}

func (l *recordingLoop) SwitchOnLoop(r *region.Region, mode modeapi.ModeID, _ modeapi.SwitchCause) error {
	l.switches = append(l.switches, mode)
	name := ""
	if r != nil {
		name = r.Name()
	}
	l.targets = append(l.targets, name)
	return nil
}

func (l *recordingLoop) ForceOnLoop(r *region.Region, mode modeapi.ModeID, cause modeapi.SwitchCause) error {
	return l.SwitchOnLoop(r, mode, cause)
}

func (l *recordingLoop) StepOnLoop(_ *region.Region, delta int, _ modeapi.SwitchCause) error {
	l.steps = append(l.steps, delta)
	return nil
}

func (l *recordingLoop) TogglePause() bool { l.toggles++; return l.toggles%2 == 1 }
func (l *recordingLoop) Resume()           { l.resumes++ }

// RegionNamed returns a region for any name in others, and records the
// switches made through it under that name.
func (l *recordingLoop) RegionNamed(name string) (*region.Region, bool) {
	r, ok := l.others[name]
	return r, ok
}

// bindings is a BindingLookup over a fixed table.
type bindings inputbindings.Table

func (b bindings) Lookup(g input.Gesture) (inputbindings.Target, bool) {
	t, ok := b[inputbindings.Key{Input: g.Input, Gesture: g.Kind}]
	return t, ok
}

// press is a press of input id.
func press(id input.ID) input.Gesture { return input.Gesture{Input: id, Kind: input.Press} }

// regionShowing is a region of its own RegionManager, switched to inst.
func regionShowing(name string, inst modeapi.ModeInstance) *region.Region {
	return regionShowingWith(name, inst, nil)
}

// regionShowingWith is regionShowing where construct, when not nil, runs with
// the Env of the instance's construction, as a mode's factory would.
func regionShowingWith(name string, inst modeapi.ModeInstance, construct func(modeapi.Env)) *region.Region {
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
	rm.SetModeFactory(func(_ modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		if construct != nil {
			construct(env)
		}
		return inst, true
	})
	// No render loop runs, so the switch applies now.
	if _, err := rm.Switch(name, modeapi.ModeID(inst.ID()), modeapi.CauseBootstrap); err != nil {
		panic(err)
	}
	r, _ := rm.RegionByName(name)
	r.SetInputFocus(true)
	return r
}

// dispatchFixture is a region showing a recording instance of dispatchMode.
func dispatchFixture() (*region.Region, *actorInstance, *recordingLoop) {
	inst := &actorInstance{id: dispatchMode}
	return regionShowing("main", inst), inst, &recordingLoop{}
}

func TestDispatchUnboundGestureDoesNothing(t *testing.T) {
	r, inst, lc := dispatchFixture()
	NewRegionInputDispatcher(bindings{}).Dispatch(r, press(input.OK), lc)
	if len(inst.invoked) != 0 || lc.resumes != 0 || lc.toggles != 0 || len(lc.steps) != 0 {
		t.Fatalf("unbound gesture acted: invoked=%v loop=%+v", inst.invoked, lc)
	}
}

func TestDispatchNilBindingsDoesNothing(t *testing.T) {
	r, inst, lc := dispatchFixture()
	NewRegionInputDispatcher(nil).Dispatch(r, press(input.OK), lc)
	if len(inst.invoked) != 0 || lc.resumes != 0 {
		t.Fatalf("nil bindings acted: invoked=%v loop=%+v", inst.invoked, lc)
	}
}

func TestDispatchPauseTogglesWithoutResuming(t *testing.T) {
	r, _, lc := dispatchFixture()
	d := NewRegionInputDispatcher(bindings{{Input: input.OK, Gesture: input.Press}: inputbindings.GlobalTarget(inputbindings.ActionPause)})
	d.Dispatch(r, press(input.OK), lc)
	d.Dispatch(r, press(input.OK), lc)
	if lc.toggles != 2 || lc.resumes != 0 {
		t.Fatalf("pause: toggles=%d resumes=%d, want 2 and 0", lc.toggles, lc.resumes)
	}
}

func TestDispatchGlobalStepsAndSwitchesAfterResuming(t *testing.T) {
	r, _, lc := dispatchFixture()
	d := NewRegionInputDispatcher(bindings{
		{Input: input.Down, Gesture: input.Press}: inputbindings.GlobalTarget(inputbindings.ActionNext),
		{Input: input.Up, Gesture: input.Press}:   inputbindings.GlobalTarget(inputbindings.ActionPrev),
		{Input: input.OK, Gesture: input.Press}:   inputbindings.GlobalTarget(inputbindings.SwitchAction("Clock")),
	})
	d.Dispatch(r, press(input.Down), lc)
	d.Dispatch(r, press(input.Up), lc)
	d.Dispatch(r, press(input.OK), lc)
	if !slices.Equal(lc.steps, []int{1, -1}) {
		t.Errorf("steps = %v, want [1 -1]", lc.steps)
	}
	if !slices.Equal(lc.switches, []modeapi.ModeID{"clock"}) {
		t.Errorf("switches = %v, want [clock]", lc.switches)
	}
	if lc.resumes != 3 {
		t.Errorf("resumes = %d, want one per action", lc.resumes)
	}
}

func TestDispatchModeTargetOnlyWhileThatModeIsActive(t *testing.T) {
	r, inst, lc := dispatchFixture()
	d := NewRegionInputDispatcher(bindings{
		{Input: input.OK, Gesture: input.Press}:   inputbindings.ModeTarget(dispatchMode, "second"),
		{Input: input.But1, Gesture: input.Press}: inputbindings.ModeTarget("clock", "next_style"),
		{Input: input.But2, Gesture: input.Press}: inputbindings.ModeTarget(dispatchMode, "unadvertised"),
	})
	d.Dispatch(r, press(input.OK), lc)
	d.Dispatch(r, press(input.But1), lc) // clock is not active
	d.Dispatch(r, press(input.But2), lc) // not advertised
	if !slices.Equal(inst.invoked, []action.ID{"second"}) {
		t.Fatalf("invoked = %v, want only [second]", inst.invoked)
	}
}

func TestDispatchActiveTargetInvokesTheShowingModeIfItAdvertisesIt(t *testing.T) {
	r, inst, lc := dispatchFixture()
	d := NewRegionInputDispatcher(bindings{
		{Input: input.OK, Gesture: input.Press}:   inputbindings.ActiveTarget("second"),
		{Input: input.But1, Gesture: input.Press}: inputbindings.ActiveTarget("next_style"), // not advertised here
	})
	d.Dispatch(r, press(input.OK), lc)
	d.Dispatch(r, press(input.But1), lc)
	if !slices.Equal(inst.invoked, []action.ID{"second"}) {
		t.Fatalf("invoked = %v, want only [second]", inst.invoked)
	}
}

func TestDispatchSlotResolvesAgainstTheActiveMode(t *testing.T) {
	r, inst, lc := dispatchFixture()
	d := NewRegionInputDispatcher(bindings{
		{Input: input.But1, Gesture: input.Press}: inputbindings.SlotTarget(0),
		{Input: input.But2, Gesture: input.Press}: inputbindings.SlotTarget(1),
		{Input: input.But3, Gesture: input.Press}: inputbindings.SlotTarget(2),
	})
	d.Dispatch(r, press(input.But2), lc)
	d.Dispatch(r, press(input.But1), lc)
	d.Dispatch(r, press(input.But3), lc) // past the mode's list: discarded
	if !slices.Equal(inst.invoked, []action.ID{"second", "first"}) {
		t.Fatalf("invoked = %v, want [second first]", inst.invoked)
	}
}

// targetingInstance is an actorInstance that asks, on every action, for the
// region named target to switch to mode.
type targetingInstance struct {
	actorInstance
	target string
	mode   modeapi.ModeID
}

func (m *targetingInstance) TakeTargetedSwitch() (string, modeapi.ModeID, bool) {
	return m.target, m.mode, m.target != ""
}

func TestDispatchTargetedSwitchGoesToTheNamedRegion(t *testing.T) {
	inst := &targetingInstance{actorInstance: actorInstance{id: dispatchMode}, target: "side", mode: "clock"}
	r := regionShowing("main", inst)
	side := regionShowing("side", &actorInstance{id: dispatchMode})
	lc := &recordingLoop{others: map[string]*region.Region{"side": side}}
	d := NewRegionInputDispatcher(bindings{{Input: input.OK, Gesture: input.Press}: inputbindings.ActiveTarget("first")})
	d.Dispatch(r, press(input.OK), lc)
	if !slices.Equal(lc.switches, []modeapi.ModeID{"clock"}) || !slices.Equal(lc.targets, []string{"side"}) {
		t.Fatalf("switches = %v on %v, want [clock] on [side]", lc.switches, lc.targets)
	}

	// A region that is not in the layout is logged and skipped.
	inst.target = "gone"
	d.Dispatch(r, press(input.OK), lc)
	if len(lc.switches) != 1 {
		t.Fatalf("switch to a missing region ran: %v", lc.switches)
	}
}

func TestDispatchToleratesRegionWithoutInstanceAndNilLoop(t *testing.T) {
	bounds := image.Rect(0, 0, 128, 128)
	r := region.NewRegion("bare", bounds, surface.New(bounds))
	d := NewRegionInputDispatcher(bindings{
		{Input: input.OK, Gesture: input.Press}:   inputbindings.SlotTarget(0),
		{Input: input.Down, Gesture: input.Press}: inputbindings.GlobalTarget(inputbindings.ActionNext),
	})
	d.Dispatch(r, press(input.OK), nil)
	d.Dispatch(r, press(input.Down), nil)
}
