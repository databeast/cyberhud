package ui

import (
	"log"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/input"
)

// RegionInputDispatcher implements region.InputDispatcher. It routes input
// events to the focused Region's active ModeInstance via its ActionHandler.
type RegionInputDispatcher struct {
	inputMapper InputMapper
}

// NewRegionInputDispatcher creates a RegionInputDispatcher with the given
// input mapper.
func NewRegionInputDispatcher(inputMapper InputMapper) *RegionInputDispatcher {
	return &RegionInputDispatcher{
		inputMapper: inputMapper,
	}
}

// Dispatch implements region.InputDispatcher. It routes a single input event
// to the specified Region's active ModeInstance:
//  1. Filters out non-press events (release) without dispatching.
//  2. Maps the raw event to a logical action via InputMapper.
//  3. Discards no-action results without invoking the handler.
//  4. If Instance() is nil, discards the action without error.
//  5. If ActionHandler() returns nil, discards the action without error.
//  6. Calls HandleAction on the handler and processes the result:
//     - Navigate: switches the region through lc, so the region's allowed
//     modes apply (Req 28.7). Without lc (no render loop) it is ignored.
//     - CursorDelta: the instance updates its own internal scroll state.
//     - Dirty: the region is implicitly marked for redraw on next render cycle.
func (d *RegionInputDispatcher) Dispatch(r *region.Region, ev input.Event, lc region.LoopControl) {
	// Only press events trigger actions; release (and any future hold) are ignored.
	if ev.Type != input.Press {
		return
	}

	// Map raw input to a logical action.
	act := modeapi.None
	if d.inputMapper != nil {
		act = d.inputMapper(ev)
	}

	// Discard no-action results.
	if act == modeapi.None {
		return
	}

	// Get the active ModeInstance from the Region.
	inst := r.Instance()
	if inst == nil {
		return
	}

	// Get the action handler from the instance.
	handler := inst.ActionHandler()
	if handler == nil {
		return
	}

	// Invoke the handler. The instance owns its cursor and item count.
	res := handler.HandleAction(act)

	// Process the result.
	if res.Navigate != "" {
		if lc == nil {
			return
		}
		if err := lc.SwitchOnLoop(r, modeapi.ModeID(res.Navigate), modeapi.CauseInput); err != nil {
			log.Printf("dispatch: navigate to %q failed for region %q: %v", res.Navigate, r.Name(), err)
		}
		return
	}

	// CursorDelta: the instance updates its own internal scroll state.
	// No external action needed — the instance's handler has already adjusted
	// its internal cursor, and BuildView on the next render will reflect it.
	// (For legacy adapters that don't own cursor state, this is a no-op.)

	// Dirty: the region will be redrawn on the next render cycle.
	// The render loop renders all regions every tick, so no explicit marking
	// is needed — the next frame will pick up any state changes.
}

// Ensure RegionInputDispatcher satisfies region.InputDispatcher at compile time.
var _ region.InputDispatcher = (*RegionInputDispatcher)(nil)
