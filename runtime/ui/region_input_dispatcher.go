package ui

import (
	"log"
	"slices"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// BindingLookup finds the target bound to a gesture. inputbindings.Store
// implements it.
type BindingLookup interface {
	Lookup(g input.Gesture) (inputbindings.Target, bool)
}

// RegionInputDispatcher implements region.InputDispatcher. It turns a bound
// gesture into an action on the focused region: a global action, or an
// action of the region's active mode.
type RegionInputDispatcher struct {
	bindings BindingLookup
}

// NewRegionInputDispatcher returns a dispatcher over bindings, which may be
// nil (every gesture is then unbound).
func NewRegionInputDispatcher(bindings BindingLookup) *RegionInputDispatcher {
	return &RegionInputDispatcher{bindings: bindings}
}

// Dispatch implements region.InputDispatcher, on the render goroutine:
//
//  1. An unbound gesture is discarded, and does not resume a paused display.
//  2. Pause toggles the render pipeline. Any other target resumes a paused
//     pipeline first, so its effect shows at once.
//  3. A global target runs on the region: next, previous, or switch to a mode
//     under the region's allowed-mode rules.
//  4. A mode target is invoked only while that mode is active on the region.
//  5. An active target is invoked on the active mode, if it advertises it.
//  6. A slot target is the active mode's action at that position, if the mode
//     has one.
//
// A mode is only invoked with an ID it advertises.
func (d *RegionInputDispatcher) Dispatch(r *region.Region, g input.Gesture, lc region.LoopControl) {
	if d.bindings == nil {
		return
	}
	t, ok := d.bindings.Lookup(g)
	if !ok {
		return
	}
	if t.Kind == inputbindings.Global && t.Action == inputbindings.ActionPause {
		if lc != nil {
			lc.TogglePause()
		}
		return
	}
	if lc != nil {
		lc.Resume()
	}
	switch t.Kind {
	case inputbindings.Global:
		d.global(r, t.Action, lc)
	case inputbindings.Mode:
		if r.CurrentMode() == t.ModeID {
			invoke(r, t.Action, lc)
		}
	case inputbindings.Active:
		invoke(r, t.Action, lc)
	case inputbindings.Slot:
		acts := catalog.Actions(r.CurrentMode())
		if t.Index < len(acts) {
			invoke(r, acts[t.Index].ID, lc)
		}
	}
}

// global runs a global action on r.
func (d *RegionInputDispatcher) global(r *region.Region, id action.ID, lc region.LoopControl) {
	if lc == nil {
		return
	}
	var err error
	switch id {
	case inputbindings.ActionNext:
		err = lc.StepOnLoop(r, +1, modeapi.CauseInput)
	case inputbindings.ActionPrev:
		err = lc.StepOnLoop(r, -1, modeapi.CauseInput)
	default:
		mode, ok := inputbindings.SwitchMode(id)
		if !ok {
			return
		}
		err = lc.SwitchOnLoop(r, modeapi.ModeID(mode), modeapi.CauseInput)
	}
	if err != nil {
		log.Printf("input: %s on region %q failed: %v", id, r.Name(), err)
	}
}

// invoke calls the action id on r's active mode, if the mode advertises it.
// A region's sequencer that implements modeapi.ActionInterceptor sees the
// action before the mode does. A mode that implements modeapi.SwitchRequester may ask for the region to
// change mode in response, and one that implements
// modeapi.TargetedSwitchRequester for another region to; the switches run on
// lc.
func invoke(r *region.Region, id action.ID, lc region.LoopControl) {
	inst := r.Instance()
	if inst == nil {
		return
	}
	// A sequencer (cycle) takes its own actions first, so they do the same on
	// whichever mode it has put on the region.
	if ic, ok := r.Sequencer().(modeapi.ActionInterceptor); ok && ic.Intercept(id) {
		return
	}
	actor, ok := inst.(modeapi.Actor)
	if !ok {
		return
	}
	if !slices.ContainsFunc(catalog.Actions(inst.ID()), func(d action.Def) bool { return d.ID == id }) {
		return
	}
	actor.Invoke(id)
	if lc == nil {
		return
	}
	if req, ok := inst.(modeapi.TargetedSwitchRequester); ok {
		if name, mode, ok := req.TakeTargetedSwitch(); ok {
			switchOther(r, name, mode, id, lc)
		}
	}
	if req, ok := inst.(modeapi.SwitchRequester); ok {
		if mode, ok := req.TakeSwitch(); ok {
			if err := lc.SwitchOnLoop(r, mode, modeapi.CauseInput); err != nil {
				log.Printf("input: %s on region %q failed: %v", id, r.Name(), err)
			}
		}
	}
}

// switchOther switches the region named name to mode, for an action id on
// region from, under the target region's allowed-mode rules.
func switchOther(from *region.Region, name string, mode modeapi.ModeID, id action.ID, lc region.LoopControl) {
	target, ok := lc.RegionNamed(name)
	if !ok {
		log.Printf("input: %s on region %q: no region %q to switch", id, from.Name(), name)
		return
	}
	if err := lc.SwitchOnLoop(target, mode, modeapi.CauseInput); err != nil {
		log.Printf("input: %s on region %q switching region %q failed: %v", id, from.Name(), name, err)
	}
}

// Ensure RegionInputDispatcher satisfies region.InputDispatcher at compile time.
var _ region.InputDispatcher = (*RegionInputDispatcher)(nil)
