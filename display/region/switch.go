package region

import (
	"log"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// switchReq is one requested mode change.
type switchReq struct {
	mode  string
	cause modeapi.SwitchCause
	// force skips the region's allowed-modes check (the shutdown takeover);
	// the mode must still be registered.
	force bool
	// done receives the outcome when a caller waits for it. Buffered (1);
	// nil when nobody waits.
	done chan error
}

// deliver reports err to the waiting caller, if any.
func (q *switchReq) deliver(err error) {
	if q.done == nil {
		return
	}
	select {
	case q.done <- err:
	default:
	}
}

// LoopControl switches modes from the render goroutine: the renderer, the
// input dispatcher, the boot handoff and the shutdown takeover. It applies the
// switch at once. Code that holds only a LoopControl cannot call the blocking
// [RegionManager.Switch], so it cannot deadlock the loop by waiting on itself.
type LoopControl interface {
	// SwitchOnLoop validates and applies a switch of r to mode.
	SwitchOnLoop(r *Region, mode modeapi.ModeID, cause modeapi.SwitchCause) error
	// ForceOnLoop is SwitchOnLoop without the allowed-modes check, for the
	// shutdown takeover.
	ForceOnLoop(r *Region, mode modeapi.ModeID, cause modeapi.SwitchCause) error
	// StepOnLoop switches r to its next (delta > 0) or previous (delta < 0)
	// allowed mode, choosing as RegionManager.Next and Prev do.
	StepOnLoop(r *Region, delta int, cause modeapi.SwitchCause) error
	// TogglePause pauses the render pipeline, or resumes it when paused, and
	// reports whether it is now paused.
	TogglePause() (paused bool)
	// Resume resumes a paused render pipeline; it does nothing when running.
	Resume()
	// RegionNamed is the loop's region with the given name or alias, for an
	// action on one region that switches another.
	RegionNamed(name string) (*Region, bool)
}

// normalizeMode is the canonical form of a mode ID.
func normalizeMode(mode string) string { return strings.ToLower(strings.TrimSpace(mode)) }

// validate checks a request against the registry and the region's allowed
// modes, without changing anything.
func (rm *RegionManager) validate(r *Region, mode string, force bool) error {
	if rm.modeValidator != nil && !rm.modeValidator(mode) {
		return &modeapi.SwitchError{Region: r.Name(), Mode: modeapi.ModeID(mode), Kind: modeapi.ErrUnknownMode}
	}
	if !force && !modeAllowed(r.modes, mode) {
		return &modeapi.SwitchError{Region: r.Name(), Mode: modeapi.ModeID(mode), Kind: modeapi.ErrNotAllowed}
	}
	return nil
}

// apply is the one path every mode switch takes: validate, run the
// activation hook, construct, activate and commit. It runs on the render
// goroutine while a RenderLoop owns the regions, otherwise on the caller's.
func (rm *RegionManager) apply(r *Region, req switchReq) error {
	mode := normalizeMode(req.mode)
	if err := rm.validate(r, mode, req.force); err != nil {
		return err
	}
	// Switching to the mode already running is a no-op, as for a queued
	// request: a second instance would activate before the first released
	// what it holds.
	if mode == r.CurrentMode() && r.Instance() != nil {
		return nil
	}
	var hook func(modeapi.ModeInstance)
	if h := rm.activationHook; h != nil {
		cause := req.cause
		hook = func(modeapi.ModeInstance) { h(r, modeapi.ModeID(mode), cause) }
	}
	// Any switch but the sequencer's own takes the region from it. The new
	// instance may install a sequencer while it activates, so the old one is
	// cleared before and put back if the switch fails.
	prevSeq := r.sequencer
	if req.cause != modeapi.CauseMode {
		r.sequencer = nil
	}
	if err := r.setMode(mode, hook); err != nil {
		if r.sequencer == nil {
			r.sequencer = prevSeq
		}
		return err
	}
	r.cause = req.cause
	r.handedOff = false
	r.bootFailed = ""
	return nil
}

// shutdownWait caps how long Shutdown waits for the modes to deactivate.
const shutdownWait = 5 * time.Second

// Shutdown deactivates every region's mode instance, concurrently, and
// leaves the regions without one, so modes release their hardware. It waits for them, at most shutdownWait. Call it after the
// RenderLoop has stopped.
func (rm *RegionManager) Shutdown() {
	var dones []<-chan struct{}
	for _, r := range rm.Regions() {
		dones = append(dones, r.retire())
	}
	deadline := time.After(shutdownWait)
	for _, d := range dones {
		select {
		case <-d:
		case <-deadline:
			log.Printf("region: modes still deactivating after %s; not waiting longer", shutdownWait)
			return
		}
	}
}

// SetActivationHook installs a function that runs inside every switch, after
// the new instance is constructed and before it is activated, whatever the
// cause (the daemon restores the mode's saved policy here). It must not call
// back into the RegionManager. Install it before the render loop starts.
func (rm *RegionManager) SetActivationHook(hook func(r *Region, mode modeapi.ModeID, cause modeapi.SwitchCause)) {
	rm.activationHook = hook
}

// Switch changes the mode of the region target names (an index or a name).
// It returns the normalized mode and the outcome:
//
//   - With no RenderLoop running (startup, tests, tools), the switch is applied
//     now, on the caller's goroutine.
//   - While a RenderLoop runs, the request is queued, the loop is woken, and
//     Switch waits until the loop has applied it, so the caller gets the real
//     result. A newer request for the region replaces this one
//     and this call returns ErrSuperseded; a loop that stops first returns
//     ErrLoopStopped.
//
// Switch must not be called from the render goroutine, which would wait on
// itself; code there uses LoopControl.
func (rm *RegionManager) Switch(target string, mode modeapi.ModeID, cause modeapi.SwitchCause) (modeapi.ModeID, error) {
	id := normalizeMode(string(mode))
	r, err := rm.resolveTarget(target)
	if err != nil {
		return "", &modeapi.SwitchError{Region: target, Mode: modeapi.ModeID(id), Kind: modeapi.ErrNoRegion, Err: err}
	}
	return modeapi.ModeID(id), rm.switchRegion(r, id, cause)
}

func (rm *RegionManager) switchRegion(r *Region, mode string, cause modeapi.SwitchCause) error {
	if err := rm.validate(r, mode, false); err != nil {
		return err
	}
	req := switchReq{mode: mode, cause: cause}
	rm.controlMu.Lock()
	if !rm.loopOwned {
		defer rm.controlMu.Unlock()
		return rm.apply(r, req)
	}
	req.done = make(chan error, 1)
	rm.queueLocked(r, &req)
	rm.controlMu.Unlock()
	return <-req.done
}

// queueLocked records req as the region's pending switch and wakes the loop.
// A request it replaces is told it was superseded. controlMu must be held.
func (rm *RegionManager) queueLocked(r *Region, req *switchReq) {
	if old := r.pending.Swap(req); old != nil {
		old.deliver(&modeapi.SwitchError{Region: r.Name(), Mode: modeapi.ModeID(old.mode), Kind: modeapi.ErrSuperseded})
	}
	select {
	case rm.wake <- struct{}{}:
	default: // a wake-up is already queued
	}
}

// applyPendingModes performs every queued mode change. It must run on the
// render goroutine. It returns the regions whose mode changed, so the loop can
// render them straight away.
func (rm *RegionManager) applyPendingModes() []*Region {
	var changed []*Region
	for _, r := range rm.Regions() {
		// Claiming the request with Swap means a request queued while this
		// one is applied is kept for the next pass, not reported superseded.
		p := r.pending.Swap(nil)
		if p == nil {
			continue
		}
		var err error
		if p.mode != r.CurrentMode() || r.Instance() == nil {
			if err = rm.apply(r, *p); err != nil {
				if p.done == nil {
					log.Printf("region %q: requested mode %q could not be applied: %v", r.Name(), p.mode, err)
				}
			} else {
				changed = append(changed, r)
			}
		}
		p.deliver(err)
	}
	return changed
}

// failPendingLocked answers every request a caller waits on with
// ErrLoopStopped. A request nobody waits on stays pending for whoever renders
// next. controlMu must be held.
func (rm *RegionManager) failPendingLocked() {
	for _, r := range rm.Regions() {
		p := r.pending.Load()
		if p == nil || p.done == nil {
			continue
		}
		if r.pending.CompareAndSwap(p, nil) {
			p.deliver(&modeapi.SwitchError{Region: r.Name(), Mode: modeapi.ModeID(p.mode), Kind: modeapi.ErrLoopStopped})
		}
	}
}

// SwitchOnLoop implements LoopControl.
func (rl *RenderLoop) SwitchOnLoop(r *Region, mode modeapi.ModeID, cause modeapi.SwitchCause) error {
	return rl.rm.apply(r, switchReq{mode: string(mode), cause: cause})
}

// ForceOnLoop implements LoopControl.
func (rl *RenderLoop) ForceOnLoop(r *Region, mode modeapi.ModeID, cause modeapi.SwitchCause) error {
	return rl.rm.apply(r, switchReq{mode: string(mode), cause: cause, force: true})
}

// RegionNamed implements LoopControl.
func (rl *RenderLoop) RegionNamed(name string) (*Region, bool) { return rl.rm.RegionByName(name) }

// StepOnLoop implements LoopControl.
func (rl *RenderLoop) StepOnLoop(r *Region, delta int, cause modeapi.SwitchCause) error {
	return rl.rm.stepOnLoop(r, delta, cause)
}

// bootstrap activates the mode of every region that has one but no instance
// (Run step 0), with CauseBootstrap. A construction failure is logged once and
// not retried until a switch request for the region arrives.
func (rl *RenderLoop) bootstrap() {
	for _, r := range rl.rm.Regions() {
		mode := r.CurrentMode()
		// A region with no factory has nothing to construct: the loop only
		// renders and flushes it (tools and tests that drive pixels directly).
		if mode == "" || r.Instance() != nil || r.bootFailed == mode || r.modeFactory == nil {
			continue
		}
		if err := rl.rm.apply(r, switchReq{mode: mode, cause: modeapi.CauseBootstrap}); err != nil {
			r.bootFailed = mode
			log.Printf("region %q: mode %q could not start: %v", r.Name(), mode, err)
		}
	}
}

// handOff lets a boot-started instance hand its region to its successor
// (modeapi.Successor), once.
func (rl *RenderLoop) handOff(r *Region, now time.Time) {
	if r.cause != modeapi.CauseBootstrap || r.handedOff {
		return
	}
	s, ok := r.Instance().(modeapi.Successor)
	if !ok {
		return
	}
	next, due := s.Next(now)
	if !due {
		return
	}
	r.handedOff = true
	if err := rl.SwitchOnLoop(r, next, modeapi.CauseBootHandoff); err != nil {
		log.Printf("region %q: boot handoff to %q failed: %v", r.Name(), next, err)
	}
}
