package region

import (
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/databeast/cyberhud/hardware/input"
)

// Renderer is the RenderLoop-layer interface called once per region per tick
// cycle to produce the current frame's visual content. Implementations
// typically delegate to the Region's active [modeapi.ModeInstance].
type Renderer interface {
	// Render renders the current frame for the given Region r. lc switches
	// modes from the render goroutine; it is nil when r is rendered without a
	// RenderLoop (tests, the snapshot harness), and then no switch is made.
	// Returns an error if rendering fails; the RenderLoop logs the error
	// and skips the Region for that frame.
	Render(r *Region, lc LoopControl) error
}

// InputDispatcher is the RenderLoop-layer interface that routes hardware input
// events to the active Region. The RenderLoop calls Dispatch after rendering
// each frame for every pending input event.
type InputDispatcher interface {
	// Dispatch delivers the input event ev to Region r, which holds input
	// focus. Implementations typically forward the event to the Region's
	// active modeapi.ModeInstance action handler, and make the switch a
	// handler asks for through lc.
	Dispatch(r *Region, g input.Gesture, lc LoopControl)
}

// PerRegionTicker is a RenderLoop-layer type that tracks the next-fire time for
// a single Region. It enables independent tick intervals so that fast-refresh
// modes (e.g. animation at 50ms) coexist with slow-refresh modes (e.g. dashboard
// at 1000ms) within the same RenderLoop.
type PerRegionTicker struct {
	region   *Region
	interval time.Duration
	lastFire time.Time
}

// RenderLoopOption is a functional option that configures a [RenderLoop].
// Options may be passed to [NewRenderLoop] at construction time or applied
// later via [RenderLoop.Apply]. The available options are:
//
//   - [WithRenderer] — sets the per-region renderer
//   - [WithInputDispatcher] — sets the input event dispatcher
//   - [WithTickRateResolver] — enables per-region deadline scheduling
type RenderLoopOption func(*RenderLoop)

// WithRenderer returns a [RenderLoopOption] that sets the [Renderer] used to
// draw each region's content every frame. The renderer r is called once per
// region per tick cycle. If no renderer is set, the loop skips rendering.
func WithRenderer(r Renderer) RenderLoopOption {
	return func(rl *RenderLoop) {
		rl.renderer = r
	}
}

// WithInputDispatcher returns a [RenderLoopOption] that sets the
// [InputDispatcher] used to route input events. The dispatcher d receives
// events from the input channel and delivers them to the input-active region.
func WithInputDispatcher(d InputDispatcher) RenderLoopOption {
	return func(rl *RenderLoop) {
		rl.dispatcher = d
	}
}

// WithTickRateResolver returns a [RenderLoopOption] that sets the
// [TickRateResolver] used to determine per-region tick intervals. The resolver
// queries registered [modeapi.TickRateProvider] values to derive each region's refresh
// rate. When a resolver is configured, [RenderLoop.Run] uses per-region
// deadline scheduling instead of the single global ticker, allowing regions
// with different refresh requirements to coexist efficiently.
func WithTickRateResolver(resolver TickRateResolver) RenderLoopOption {
	return func(rl *RenderLoop) {
		rl.tickRateResolver = resolver
	}
}

// RenderLoop coordinates per-frame rendering across all Regions and flushing
// to Physical Screens. Without a TickRateResolver it renders every region on one
// global 1000ms tick. When a TickRateResolver is configured, it uses
// per-region deadline scheduling.
type RenderLoop struct {
	rm               *RegionManager
	fp               *FlushPath
	events           <-chan input.Gesture
	tick             time.Duration
	stopCh           chan struct{}
	stopOnce         sync.Once
	renderer         Renderer
	dispatcher       InputDispatcher
	tickRateResolver TickRateResolver
	regionTickers    []*PerRegionTicker

	// paused stops rendering and flushing; the panel keeps its last frame
	// and every region's clock is held. Input is still read, so an action can
	// resume it. Only the render goroutine reads or writes it.
	paused bool
}

// TogglePause implements LoopControl.
func (rl *RenderLoop) TogglePause() bool {
	if rl.paused {
		rl.Resume()
	} else {
		rl.pause()
	}
	return rl.paused
}

func (rl *RenderLoop) pause() {
	if rl.paused {
		return
	}
	rl.paused = true
	for _, r := range rl.rm.Regions() {
		if c := r.Clock(); c != nil {
			c.Hold()
		}
	}
	log.Printf("render loop: paused")
}

// Resume implements LoopControl. Every region is due at once, so the change
// that resumed the loop shows straight away.
func (rl *RenderLoop) Resume() {
	if !rl.paused {
		return
	}
	rl.paused = false
	regions := rl.rm.Regions()
	for _, r := range regions {
		if c := r.Clock(); c != nil {
			c.Release()
		}
	}
	rl.markDue(regions, time.Now())
	log.Printf("render loop: resumed")
}

// applyPending applies queued layout and mode changes, resuming a paused
// loop when any applied or a resume was requested. It reports whether the
// layout changed, and the regions whose mode changed.
func (rl *RenderLoop) applyPending() (bool, []*Region) {
	layout := rl.applyPendingLayouts()
	changed := rl.rm.applyPendingModes()
	if rl.rm.resumeRequested.Swap(false) || layout || len(changed) > 0 {
		rl.Resume()
	}
	return layout, changed
}

// NewRenderLoop creates a new [RenderLoop] that coordinates rendering across
// all regions managed by rm, flushing completed frames through fp.
//
// The loop is not started on construction — call [RenderLoop.Run] to begin the
// render cycle. Run blocks until [RenderLoop.Stop] is called.
//
// After construction, use [RenderLoop.Apply] to configure the loop with
// [RenderLoopOption] values:
//
//   - [WithRenderer] — required for rendering to occur
//   - [WithInputDispatcher] — required for input event delivery
//   - [WithTickRateResolver] — enables per-region deadline scheduling; without
//     it, every region renders on one global 1000ms tick
//
// Parameters:
//   - rm: the [RegionManager] whose allocated regions are rendered each frame
//   - fp: the [FlushPath] used to push rendered frames to hardware screens
//   - events: input event channel; may be nil if no input source is available
//   - opts: zero or more [RenderLoopOption] values applied at construction
//
// Returns the configured (but not yet running) RenderLoop.
func NewRenderLoop(rm *RegionManager, fp *FlushPath, events <-chan input.Gesture, opts ...RenderLoopOption) *RenderLoop {
	rl := &RenderLoop{
		rm:     rm,
		fp:     fp,
		events: events,
		tick:   1000 * time.Millisecond,
		stopCh: make(chan struct{}),
	}
	for _, opt := range opts {
		opt(rl)
	}
	return rl
}

// Stop signals the render loop to terminate. The currently executing frame
// completes, and then [RenderLoop.Run] returns. Stop may be called from any
// goroutine, any number of times.
func (rl *RenderLoop) Stop() {
	rl.stopOnce.Do(func() { close(rl.stopCh) })
}

// Apply applies one or more [RenderLoopOption] values to the RenderLoop after
// construction. This is the primary way to configure the loop when
// [ActivatePanel] returns a pre-built RenderLoop that still needs a renderer
// and dispatcher wired in. The accepted options are [WithRenderer],
// [WithInputDispatcher], and [WithTickRateResolver].
//
// Apply must be called before [RenderLoop.Run]; applying options while the loop
// is running is not safe for concurrent use.
func (rl *RenderLoop) Apply(opts ...RenderLoopOption) {
	for _, opt := range opts {
		opt(rl)
	}
}

// initRegionTickers builds the per-region ticker slice from the currently
// allocated regions and the configured TickRateResolver. Called once at the
// start of Run when a TickRateResolver is configured.
func (rl *RenderLoop) initRegionTickers() {
	regions := rl.rm.Regions()
	now := time.Now()
	rl.regionTickers = make([]*PerRegionTicker, 0, len(regions))
	for _, r := range regions {
		interval := rl.tickRateResolver.TickInterval(r.CurrentMode(), fastPanel(r))
		rl.regionTickers = append(rl.regionTickers, &PerRegionTicker{
			region:   r,
			interval: interval,
			lastFire: now.Add(-interval), // ensure first frame is immediately due
		})
	}
}

// applyPendingLayouts applies queued layout replacements on the render
// goroutine and tells the renderer to drop its state for the regions removed.
// It reports whether any layout changed.
func (rl *RenderLoop) applyPendingLayouts() bool {
	removed, changed := rl.rm.applyPendingLayouts()
	if f, ok := rl.renderer.(RegionForgetter); ok {
		for _, r := range removed {
			f.Forget(r)
		}
	}
	return changed
}

// Run blocks the calling goroutine, rendering all regions and flushing each
// frame at the configured tick interval until [RenderLoop.Stop] is called.
// It renders and flushes one complete frame immediately before entering the
// main scheduling loop or processing any input events.
//
// When a [TickRateResolver] is configured (via [WithTickRateResolver]), Run
// initializes per-region tickers from the allocated regions and uses
// deadline-based scheduling instead of a single global ticker. In this mode
// each region has an independent deadline and only regions whose deadline has
// elapsed are rendered each cycle.
//
// Run must be called at most once per RenderLoop. The caller should arrange
// for [RenderLoop.Stop] to be called from another goroutine when shutdown is
// desired.
func (rl *RenderLoop) Run() {
	// Step 0: Take ownership of the regions. From here on, mode changes made
	// through the RegionManager from other goroutines are queued and applied
	// on this goroutine (see RegionManager.Switch), so nothing swaps a
	// region's instance or clears its surface while it is being rendered.
	rl.rm.acquireForLoop()
	defer rl.rm.releaseFromLoop()
	rl.applyPending()
	rl.bootstrap()

	// Step 1: Initialize per-region tickers before anything else.
	// Tickers must exist before the first render because renderDueRegions
	// iterates the ticker slice to decide which regions to draw. Without
	// initialization here, the first frame would render zero regions and
	// the panel would appear blank until the scheduling loop's first cycle.
	if rl.tickRateResolver != nil {
		rl.initRegionTickers()
	}

	// Step 2: Render and flush one complete frame immediately.
	// This guarantees visible content appears on screen before the loop
	// starts sleeping for tick intervals. Without this, the display stays
	// blank for up to one full tick interval (potentially 1000ms) after
	// activation — unacceptable for the user experience on panel startup.
	if rl.tickRateResolver != nil {
		rl.renderDueRegions(time.Now())
	} else {
		rl.renderFrame()
	}
	rl.flush()

	// Step 3: Check for stop after the first frame.
	// Run honors Stop even if it was called during initialization or first
	// render. Without this check, a race between Stop and the scheduling
	// loop could cause one extra unwanted frame cycle.
	select {
	case <-rl.stopCh:
		return
	default:
	}

	// Step 4: Select the scheduling mode.
	// This decision is deferred until after the first frame because both
	// paths (global ticker and per-region deadlines) block indefinitely.
	// Choosing here lets the first frame render unconditionally regardless
	// of which scheduling strategy is active. If this selection happened
	// before the first render, we would need duplicated first-frame logic
	// inside both runPerRegion and runGlobalTicker.
	//
	// Deadline-based scheduling (runPerRegion) solves the problem of modes
	// with different refresh rates coexisting in the same loop: an animation
	// mode at 50ms and a dashboard mode at 1000ms must not force the slower
	// mode to wake at the faster mode's rate. Per-region deadlines let each
	// region sleep independently, avoiding wasted render cycles and CPU
	// usage. Without this, a single global ticker at the fastest rate would
	// re-render idle regions 20× more often than necessary.
	if rl.tickRateResolver != nil {
		rl.runPerRegion()
		return
	}

	// Fall back to global ticker when no resolver is set.
	rl.runGlobalTicker()
}

// runGlobalTicker is the fallback loop used when no TickRateResolver is set:
// every region renders on one shared ticker at the loop's tick interval.
func (rl *RenderLoop) runGlobalTicker() {
	ticker := time.NewTicker(rl.tick)
	defer ticker.Stop()

	for {
		select {
		case <-rl.stopCh:
			return
		case <-rl.rm.wake:
			// A mode change was requested: apply it and show it now rather
			// than at the next tick.
			rl.applyPending()
			if !rl.paused {
				rl.renderFrame()
				rl.flush()
			}
			rl.processInput()
		case ev, ok := <-rl.events:
			// Input wakes the loop: the focused region shows the press now,
			// not at the next tick. An action that resumed a paused
			// loop shows every region.
			wasPaused := rl.paused
			if r := rl.dispatchInput(rl.receiveInput(ev, ok)); r != nil {
				rl.applyPending()
				switch {
				case rl.paused:
				case wasPaused:
					rl.renderFrame()
					rl.flush()
				default:
					rl.safeRender(r)
					rl.flush()
				}
			}
		case <-ticker.C:
			frameStart := time.Now()

			rl.applyPending()
			if !rl.paused {
				rl.renderFrame()
				rl.flush()
			}
			rl.processInput()

			// If frame time exceeded tick interval, reset the ticker to avoid
			// drift accumulation. The next frame begins immediately on the next
			// ticker fire (which will already be ready if we're late).
			elapsed := time.Since(frameStart)
			if elapsed >= rl.tick {
				ticker.Reset(rl.tick)
			}
		}
	}
}

// runPerRegion implements per-region deadline-based scheduling.
// It sleeps until the earliest region deadline, renders all due regions,
// flushes once, and processes input.
func (rl *RenderLoop) runPerRegion() {
	for {
		// Compute minimum sleep duration across all region deadlines. A
		// paused loop has no deadline: it sleeps until stop, a request or
		// input.
		sleepDur := rl.minSleepDuration()

		var pressed *Region
		if rl.paused || sleepDur > 0 {
			var timer *time.Timer
			var fire <-chan time.Time
			if !rl.paused {
				timer = time.NewTimer(sleepDur)
				fire = timer.C
			}
			select {
			case <-rl.stopCh:
				stopTimer(timer)
				return
			case <-rl.rm.wake:
				// A mode change was requested; handle it now, not at the
				// next deadline (which may be seconds away).
			case ev, ok := <-rl.events:
				// Input wakes the loop too, and the focused region renders
				// this pass rather than at its deadline.
				pressed = rl.dispatchInput(rl.receiveInput(ev, ok))
			case <-fire:
			}
			stopTimer(timer)
		} else {
			// Check for stop without sleeping.
			select {
			case <-rl.stopCh:
				return
			default:
			}
		}

		now := time.Now()

		// Apply requested mode changes, then re-derive tick intervals for
		// regions whose mode has changed.
		layoutChanged, changed := rl.applyPending()
		if layoutChanged {
			// The set of regions changed, so the schedule is rebuilt from it.
			rl.initRegionTickers()
		}
		rl.rederiveTickIntervals()
		// A region that just switched mode renders immediately rather than
		// waiting out the previous mode's interval, and so does one that
		// just took input.
		rl.markDue(changed, now)
		if pressed != nil {
			rl.markDue([]*Region{pressed}, now)
		}
		if rl.paused {
			rl.processInput()
			continue
		}

		// Render only regions whose deadline has elapsed.
		rl.renderDueRegions(now)
		rl.flush()
		rl.processInput()
	}
}

// stopTimer stops t, if there is one.
func stopTimer(t *time.Timer) {
	if t != nil {
		t.Stop()
	}
}

// minSleepDuration computes the minimum time until the next region deadline fires.
// Returns 0 if any deadline is already past.
func (rl *RenderLoop) minSleepDuration() time.Duration {
	now := time.Now()
	minDur := time.Duration(1<<63 - 1) // max duration

	for _, rt := range rl.regionTickers {
		deadline := rt.lastFire.Add(rt.interval)
		remaining := deadline.Sub(now)
		if remaining <= 0 {
			return 0
		}
		if remaining < minDur {
			minDur = remaining
		}
	}

	if len(rl.regionTickers) == 0 {
		return rl.tick
	}

	return minDur
}

// renderDueRegions renders only regions whose deadline has elapsed (deadline ≤ now),
// then advances each rendered region's deadline by its tick interval. If the
// advanced deadline is still strictly in the past (the region is more than one
// interval behind), its schedule resynchronizes to now so the loop does not
// render it back-to-back to catch up.
// On render error or panic, the region's deadline is still advanced.
func (rl *RenderLoop) renderDueRegions(now time.Time) {
	if rl.renderer == nil {
		return
	}

	for _, rt := range rl.regionTickers {
		deadline := rt.lastFire.Add(rt.interval)
		if deadline.After(now) {
			continue // not due yet
		}

		// Render this region (safe from panics).
		rl.safeRender(rt.region)

		// Advance deadline regardless of render success/failure. If that still
		// leaves the region due (a render overran its interval, or the loop
		// stalled), resynchronize to now rather than rendering back-to-back
		// to pay off every missed frame.
		rt.lastFire = rt.lastFire.Add(rt.interval)
		if rt.lastFire.Add(rt.interval).Before(now) {
			rt.lastFire = now
		}
	}
}

// markDue makes each of regions due at now, so renderDueRegions draws it this
// pass.
func (rl *RenderLoop) markDue(regions []*Region, now time.Time) {
	for _, r := range regions {
		for _, rt := range rl.regionTickers {
			if rt.region == r {
				rt.lastFire = now.Add(-rt.interval)
			}
		}
	}
}

// rederiveTickIntervals checks each region ticker's mode against the resolver
// and updates the interval if the mode has changed since the ticker was created.
func (rl *RenderLoop) rederiveTickIntervals() {
	for _, rt := range rl.regionTickers {
		newInterval := rl.tickRateResolver.TickInterval(rt.region.CurrentMode(), fastPanel(rt.region))
		if newInterval != rt.interval {
			rt.interval = newInterval
		}
	}
}

// renderFrame renders all Regions in allocation order.
// On render error or panic, the Region is skipped and its surface left unchanged.
func (rl *RenderLoop) renderFrame() {
	if rl.renderer == nil {
		return
	}

	regions := rl.rm.Regions()
	for _, r := range regions {
		rl.safeRender(r)
	}
}

// safeRender calls the renderer for a single Region, recovering from panics.
func (rl *RenderLoop) safeRender(r *Region) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("render loop: panic rendering region %q: %v\n%s", r.Name(), rec, debug.Stack())
		}
	}()

	if err := rl.renderer.Render(r, rl); err != nil {
		log.Printf("render loop: error rendering region %q: %v", r.Name(), err)
	}
	r.present()
	if r.Instance() != nil {
		now := r.Clock().Now()
		rl.handOff(r, now)
		if s := r.sequencer; s != nil {
			s.Tick(now)
		}
	}
}

// flush calls FlushPath.Flush to push all Physical Screens.
func (rl *RenderLoop) flush() {
	if rl.fp == nil {
		return
	}
	if err := rl.fp.Flush(); err != nil {
		log.Printf("render loop: flush error: %v", err)
	}
}

// processInput drains all pending input events and dispatches them to the
// input-active Region.
func (rl *RenderLoop) processInput() { rl.dispatchInput(nil) }

// dispatchInput dispatches first, when not nil (an event the scheduling
// select already received), then every pending event, to the input-active
// Region, which it returns (nil if there is none or nothing was dispatched).
// A closed events channel is dropped so the selects stop waking on it.
func (rl *RenderLoop) dispatchInput(first *input.Gesture) *Region {
	if rl.events == nil && first == nil {
		return nil
	}
	active := rl.rm.InputActiveRegion()
	dispatched := false
	deliver := func(ev input.Gesture) {
		if active != nil && rl.dispatcher != nil {
			rl.dispatcher.Dispatch(active, ev, rl)
			dispatched = true
		}
	}
	if first != nil {
		deliver(*first)
	}
drain:
	for rl.events != nil {
		select {
		case ev, ok := <-rl.events:
			if !ok {
				rl.events = nil
				break drain
			}
			deliver(ev)
		default:
			break drain
		}
	}
	if !dispatched {
		return nil
	}
	return active
}

// receiveInput turns a receive from the events channel in a scheduling select
// into an event to dispatch, or nil when the channel was closed (and is then
// dropped).
func (rl *RenderLoop) receiveInput(ev input.Gesture, ok bool) *input.Gesture {
	if !ok {
		rl.events = nil
		return nil
	}
	return &ev
}
