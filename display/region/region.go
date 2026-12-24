package region

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"strings"
	"sync/atomic"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// ModeFactory constructs the [modeapi.ModeInstance] for a mode ID, given the
// [modeapi.Env] of the region it is for: the region's own name, hints and
// clock. It is set on each Region via [Region.SetModeFactory] by the
// runtime layer that can import both the region and displaymodes packages.
//
// Returns (instance, true) on success, or (nil, false) if the mode is unknown.
// The function may panic if the underlying factory panics — callers must recover.
type ModeFactory = modeapi.Factory

// Region is the Region architectural component: a named, non-overlapping
// rectangular area of the VirtualDisplay that serves as the unit of display mode
// lifecycle, rendering, and input focus. Each Region owns a rendering surface that
// is a zero-copy sub-image of the VirtualDisplay framebuffer, and manages its own
// modeapi.ModeInstance lifecycle including construction, activation, deactivation, and panic
// recovery.
type Region struct {
	name         string
	bounds       image.Rectangle
	surface      *surface.Surface
	controller   string
	alias        string // optional extra name, lowercase; see Slice.Alias
	sliced       bool   // created by a layout replacement rather than at startup
	ownModes     bool   // modes came from the region's own layout entry
	modes        []string
	textHints    textlayout.TextHints
	inputFocus   bool
	screens      []ScreenPosition
	panelProduct string               // normalized panel product name for TextHints propagation
	panelPPI     float64              // panel-level PPI for cascading into TextHints
	configPPI    float64              // config-level PPI override; zero means "no override"
	instance     modeapi.ModeInstance // active mode instance; nil before the first mode switch
	modeFactory  ModeFactory          // injected by runtime; setMode panics while nil
	gate         *modeGate            // the manager's per-mode deactivation tracking; nil outside a manager
	ref          RegionRef            // assigned by the manager; zero outside one
	clock        *frameclock.Clock
	peers        func() []modeapi.RegionInfo // the manager's regions; nil outside one

	// orientation turns the region's content clockwise within its bounds. ""
	// is normal. A turned region's surface is a private buffer in the turned
	// shape that the mode draws on; present copies it, turned, into view, the
	// region's rectangle of the VirtualDisplay. view is nil when not turned.
	orientation driver.Orientation
	view        *surface.Surface

	// mode is the committed mode ID. It is written only where the instance is
	// (by setMode on the render goroutine once a RenderLoop runs) but read from
	// any goroutine (console status, coordinator queries), hence atomic.
	mode atomic.Pointer[string]

	// pending is a mode change requested through the RegionManager while a
	// RenderLoop owns this region, not yet applied. nil means none. See
	// RegionManager.Switch for the threading model.
	pending atomic.Pointer[switchReq]

	// cause is why the current instance was activated. Render goroutine only.
	cause modeapi.SwitchCause
	// sequencer rotates the region's modes from outside any instance; see
	// modeapi.Sequencer. Render goroutine only.
	sequencer modeapi.Sequencer
	// handedOff is set once a boot-started instance has handed the region to
	// its successor, so the handoff happens once. Render goroutine only.
	handedOff bool
	// bootFailed is the mode whose bootstrap construction last failed, so it
	// is not retried every frame. A switch request clears it.
	// Render goroutine only.
	bootFailed string
}

func (r *Region) storeMode(modeID string) { r.mode.Store(&modeID) }

// targetMode is the mode this region is heading to: a pending request if
// there is one, otherwise the committed mode. Next/Prev step from here so two
// quick requests advance twice instead of both stepping from the same mode.
func (r *Region) targetMode() string {
	if p := r.pending.Load(); p != nil {
		return p.mode
	}
	return r.CurrentMode()
}

// NewRegion creates a Region with the given name, bounds, and surface.
// The name parameter is the unique identifier for this region. The bounds parameter
// is the rectangle in VirtualDisplay coordinates. The surf parameter is the
// rendering surface (typically a zero-copy sub-image of the VirtualDisplay).
// TextHints are initialized from the surface's bounds using DefaultTextHints.
func NewRegion(name string, bounds image.Rectangle, surf *surface.Surface) *Region {
	return &Region{
		name:      name,
		bounds:    bounds,
		surface:   surf,
		textHints: textlayout.DefaultTextHints(image.Rect(0, 0, bounds.Dx(), bounds.Dy())),
		clock:     frameclock.New(),
	}
}

// NewRegionWithScreens creates a Region with the given name, bounds, surface, and
// screen positions. The name parameter is the unique identifier. The bounds parameter
// is the rectangle in VirtualDisplay coordinates. The surf parameter is the rendering
// surface. The screens parameter provides physical screen geometry for hardware-aware
// TextHints resolution (always sized to the Region's own PixelWidth/PixelHeight):
//   - Region entirely within one Physical Screen: start from that screen's
//     HintProvider (default base when it has none) and take the screen's Capability
//   - Region spans multiple Physical Screens: default base, with the lowest
//     Capability of the screens spanned
//   - No screens, or none overlapping the Region: default base and capability
//
// The panelProduct parameter is the normalized panel product name propagated into
// TextHints.PanelProduct so display modes can resolve style aliases.
// The panelPPI parameter is the panel-level PPI used for cascading into TextHints.PPI.
// The configPPI parameter is the user-supplied config file PPI override; it sits
// between panelPPI and AssumedPPI in the PPI cascade. Zero means no override.
func NewRegionWithScreens(name string, bounds image.Rectangle, surf *surface.Surface, screens []ScreenPosition, panelProduct string, panelPPI float64, configPPI float64) *Region {
	r := &Region{
		name:         name,
		bounds:       bounds,
		surface:      surf,
		screens:      screens,
		panelProduct: strings.TrimSpace(panelProduct),
		panelPPI:     panelPPI,
		configPPI:    configPPI,
		clock:        frameclock.New(),
	}
	r.textHints = r.resolveTextHints()
	return r
}

// Clock returns the Region's animation clock.
func (r *Region) Clock() *frameclock.Clock {
	return r.clock
}

// SetClock replaces the Region's animation clock. It must be called before
// the first mode switch, since the clock is handed to each mode instance in
// the Env its factory receives.
// Snapshot tests use it to install a manual clock; production regions keep the
// real-time clock they are constructed with.
func (r *Region) SetClock(clock *frameclock.Clock) {
	if clock == nil {
		panic(fmt.Sprintf("region %q: SetClock(nil)", r.name))
	}
	r.clock = clock
}

// resolvePPI determines the PPI for a region based on cascading priority:
// Screen.PPI → Panel.PPI → Config.PPI → 96.0 default. The default ensures
// PPI-aware logic is always active for hardware-backed regions.
func resolvePPI(screenPPI, panelPPI, configPPI float64) float64 {
	if screenPPI > 0 {
		return screenPPI
	}
	if panelPPI > 0 {
		return panelPPI
	}
	if configPPI > 0 {
		return configPPI
	}
	return AssumedPPI
}

// AssumedPPI is the pixel density substituted when no layer of the stack reports a
// real one.
//
// # This number is a fiction, and it matters that you know it
//
// tiercatalog's tier targets are specified in millimetres (DefaultTargetsMM:
// colossal is 18mm) because legibility is a physical property, not a pixel count.
// Converting those to pixels requires real pixel density. This constant is what
// gets used when none is available, and 96 DPI is a desktop-monitor figure. Small
// embedded panels are nothing like it: a 1.3-inch 240x240 display is roughly 260
// PPI, so an 18mm request resolves to 68px here when the physically correct answer
// would be about 184px.
//
// The conversion is therefore internally consistent but not physically meaningful
// on most of this project's hardware. Tier sizes currently behave as "absolute
// pixel sizes wearing millimetre clothing."
//
// # The correct fix, and why it is not simply changing this line
//
// The fix is for panel drivers to report real PPI, which they are positioned to do
// since they know their own diagonal and resolution. The plumbing already exists:
// resolvePPI prefers screen, then panel, then config PPI, and only falls back here.
// Populating ScreenPosition.PPI or the panel-level value makes the millimetre
// intent real, per panel, with no change to the tables.
//
// Setting this to zero instead would route tiercatalog through its pixel-target
// fallback (DefaultTargetsPx). That was considered and rejected: those targets are
// also absolute and equally arbitrary, so it swaps one guess for another while
// visibly shrinking text on every large panel — colossal would drop from 68px to
// 40px on an 800px-tall display. Changing it is a one-line edit if that tradeoff is
// ever wanted, but it should be a deliberate visual decision, not a silent one.
//
// tiercatalog does bound every resolved target to a fraction of the region height
// (see maxTierHeightFraction there), so this fiction cannot request a glyph
// taller than the panel it is drawn on.
const AssumedPPI = 96.0

// resolveTextHints determines the appropriate TextHints for this Region based on
// how it relates to the underlying Physical Screens.
// All paths use the full bounds dimensions for PixelWidth/PixelHeight.
// PanelProduct and ScreenName are set on all paths before returning.
func (r *Region) resolveTextHints() textlayout.TextHints {
	// A region turned by 90° lays out in the turned shape.
	width, height := r.bounds.Dx(), r.bounds.Dy()
	if deg := r.orientation.Degrees(); deg == 90 || deg == 270 {
		width, height = height, width
	}

	// Branch 1: No screens known — the Region was created without hardware context
	// (e.g., in tests or headless mode). Default hints assume standard glyph metrics
	// and full scrolling capability. Without this fallback, modes would receive a
	// zero-valued TextHints struct and produce no visible text output.
	if len(r.screens) == 0 {
		hints := textlayout.Resolve(textlayout.HintSpec{Width: width, Height: height, Base: textlayout.DefaultBase()})
		return r.applyProductIdentity(hints, nil)
	}

	// Determine which Physical Screens geometrically overlap this Region. Only
	// overlapping screens can contribute hardware-specific capabilities (e.g., a
	// slow-refresh screen). Non-overlapping screens are irrelevant because the
	// Region will never be flushed to them.
	var overlapping []ScreenPosition
	for _, s := range r.screens {
		if !r.bounds.Intersect(s.Bounds).Empty() {
			overlapping = append(overlapping, s)
		}
	}

	if len(overlapping) == 0 {
		// No geometric overlap — same as having no screens. Falling through to the
		// single-screen or multi-screen branches would produce incorrect results
		// because there is no hardware to derive capabilities from.
		hints := textlayout.Resolve(textlayout.HintSpec{Width: width, Height: height, Base: textlayout.DefaultBase()})
		return r.applyProductIdentity(hints, nil)
	}

	// Determine if the Region fits entirely within a single Physical Screen. This
	// distinction matters because a single containing screen can provide an authoritative
	// hardware capability (e.g., a slow-refresh display).
	// If we skipped this check and always used defaults, modes running on specialty
	// hardware would ignore that hardware's constraints.
	var containingScreen *ScreenPosition
	for i := range overlapping {
		if r.bounds.In(overlapping[i].Bounds) {
			containingScreen = &overlapping[i]
			break
		}
	}

	// Branch 2: Region is entirely within one Physical Screen — start from that
	// screen's HintProvider (when it has one) and take the screen's declared
	// Capability, while sizing the hints to the Region's own dimensions. If we
	// used the screen's pixel dimensions instead, modes would miscalculate text
	// layout for regions smaller than the full screen.
	if containingScreen != nil {
		ppi := resolvePPI(containingScreen.PPI, r.panelPPI, r.configPPI)
		base := textlayout.DefaultBase()
		if containingScreen.HintProvider != nil {
			base = containingScreen.HintProvider()
		}
		// The screen's declared capability is the only source; whatever the
		// provider reported is overwritten.
		base.Capability = containingScreen.Capability
		hints := textlayout.Resolve(textlayout.HintSpec{Width: width, Height: height, PPI: ppi, Base: base})
		return r.applyProductIdentity(hints, containingScreen)
	}

	// Branch 3: Region spans multiple Physical Screens — no single screen's
	// capability is authoritative (e.g., one screen may be slow and another
	// fast). The base is the default one with standard glyph metrics, and the
	// capability is the lowest of the screens spanned, so nothing is drawn that
	// one of them cannot show.
	// No single screen supplies a PPI, so it comes from the panel, then the
	// config, then the AssumedPPI default.
	ppi := resolvePPI(0, r.panelPPI, r.configPPI)
	spanned := make([]panelcap.Capability, len(overlapping))
	for i, s := range overlapping {
		spanned[i] = s.Capability
	}
	base := textlayout.DefaultBase()
	base.Capability = panelcap.Lowest(spanned...)
	hints := textlayout.Resolve(textlayout.HintSpec{Width: width, Height: height, PPI: ppi, Base: base})
	return r.applyProductIdentity(hints, nil)
}

// applyProductIdentity sets PanelProduct and ScreenName on hints before returning.
// PanelProduct is the normalized panel product name stored on the Region.
// ScreenName is derived from the containing screen's Name field when the panel has
// multiple screens; it is empty for single-screen panels.
func (r *Region) applyProductIdentity(hints textlayout.TextHints, containingScreen *ScreenPosition) textlayout.TextHints {
	hints.PanelProduct = r.panelProduct

	// ScreenName is set only for multi-screen panels. For single-screen panels
	// (exactly one screen in the topology), ScreenName remains empty because
	// there is no disambiguation needed for alias compound key resolution.
	if len(r.screens) > 1 && containingScreen != nil {
		hints.ScreenName = containingScreen.Name
	}

	return hints
}

// Name returns the Region's unique identifier within the RegionManager.
func (r *Region) Name() string {
	return r.name
}

// Bounds returns the Region's bounding rectangle in VirtualDisplay coordinates.
// This is the absolute position within the VirtualDisplay framebuffer, not local
// coordinates.
func (r *Region) Bounds() image.Rectangle {
	return r.bounds
}

// Surface returns the Region's rendering surface with local coordinate origin at
// (0,0). The surface is a zero-copy sub-image of the VirtualDisplay framebuffer,
// so pixel writes are immediately visible in the parent buffer.
func (r *Region) Surface() *surface.Surface {
	return r.surface
}

// TextHints returns text layout hints scoped to this Region's pixel dimensions
// and hardware capabilities. These hints inform display modes how to lay out text
// content (glyph metrics, scrolling support, ticker direction) for this Region.
func (r *Region) TextHints() textlayout.TextHints {
	return r.textHints
}

// Controller returns the logical controller identifier associated with the Region.
func (r *Region) Controller() string {
	return r.controller
}

// Alias returns the Region's optional extra name, or "" if it has none.
func (r *Region) Alias() string {
	return r.alias
}

// Orientation returns how the Region's content is turned within its bounds.
func (r *Region) Orientation() driver.Orientation {
	if r.orientation == "" {
		return driver.OrientationNormal
	}
	return r.orientation
}

// turn makes the Region draw turned by o. Its mode then draws on a private
// buffer in the turned shape, and its hints describe that shape. It must be
// called before the first mode switch, as hints are handed to each instance in
// the Env at construction.
func (r *Region) turn(o driver.Orientation) {
	if o.Degrees() == 0 {
		return
	}
	w, h := r.bounds.Dx(), r.bounds.Dy()
	if deg := o.Degrees(); deg == 90 || deg == 270 {
		w, h = h, w
	}
	r.orientation = o
	r.view = r.surface
	r.surface = surface.New(image.Rect(0, 0, w, h))
	r.textHints = r.resolveTextHints()
}

// present copies a turned Region's drawing into its rectangle of the
// VirtualDisplay. It does nothing for a Region that is not turned, which
// draws there directly. It runs on the render goroutine after each render.
func (r *Region) present() {
	if r.view == nil {
		return
	}
	rotateBuf(r.surface.FrameBuffer(), r.view.FrameBuffer(), r.orientation.Degrees())
}

// retire starts deactivating the Region's mode instance, without waiting, and
// leaves the Region without one. It returns a channel closed when the
// deactivation has finished (already closed when there was no instance). It
// is called on a region a layout replacement discards, and on every region at
// shutdown.
func (r *Region) retire() <-chan struct{} {
	old := r.instance
	r.instance = nil
	if old == nil {
		done := make(chan struct{})
		close(done)
		return done
	}
	return r.deactivate(old, r.CurrentMode())
}

// Modes returns the Region's allowed mode IDs in configured order.
func (r *Region) Modes() []string {
	out := make([]string, len(r.modes))
	copy(out, r.modes)
	return out
}

// SetModeFactory registers factory as the ModeFactory used by setMode to construct
// modeapi.ModeInstance values for this Region.
//
// The factory parameter is a modeapi.Factory: it receives a mode ID and a
// modeapi.Env (region name, text hints, clock) and returns a modeapi.ModeInstance and
// a boolean indicating whether the mode was recognized. SetModeFactory must be
// called before any mode switch: setMode panics when no factory is wired, to
// surface the misconfiguration immediately at startup.
//
// Typically this is called by the runtime layer that can import both the region and
// displaymodes packages, avoiding circular imports between them.
func (r *Region) SetModeFactory(factory ModeFactory) {
	r.modeFactory = factory
}

// setMode transitions this Region to a new display mode identified by modeID.
// It returns a *modeapi.SwitchError if the mode change fails (factory panic,
// unknown mode, or activation panic); on error the previous mode remains active.
// Callers switch modes through RegionManager (Switch, or LoopControl on the
// render goroutine), which validates the request first; see rm.apply.
//
// SetModeFactory must be called before setMode — if no ModeFactory has been wired,
// setMode panics to surface the misconfiguration immediately at startup.
//
// beforeActivate, when non-nil, runs on the new instance after construction
// and before Activate (the policy-restore hook).
//
// setMode performs the following ordered lifecycle steps:
//
//  1. Normalize modeID — lowercase and trim whitespace.
//  2. Construct new instance via ModeFactory with panic recovery — if the factory
//     panics, the error is logged, the previous mode is retained, and the panic
//     is returned as an error.
//  3. Reject unknown mode — if the factory returns found=false, return an error
//     without touching the current state.
//  4. Wait for deactivation — if an earlier instance of the same mode (in this
//     or another region) is still deactivating, wait for it to finish.
//  5. Activate new instance with panic recovery — call Activate on the new
//     modeapi.ModeInstance. If Activate panics, attempt Deactivate on the new instance
//     (also wrapped in recovery), discard the new instance, retain the previous
//     mode, and return the panic as an error.
//  6. Clear surface — fill the Region's surface with opaque black to avoid visual
//     artifacts from the previous mode, only once activation has succeeded.
//  7. Deactivate old instance — run Deactivate on the previous
//     modeapi.ModeInstance in its own goroutine and do not wait for it (a bare
//     Region without a manager does wait); a call still running after 5 seconds
//     is logged as slow, not cancelled. The new instance is stored and modeID is
//     updated only after successful activation.
func (r *Region) setMode(modeID string, beforeActivate func(modeapi.ModeInstance)) error {
	// Step 1 — Normalize: lowercase and trim the mode ID before any lookup.
	// This must be first so that all subsequent logic uses a canonical key.
	// If skipped, lookups become case-sensitive and whitespace-sensitive, causing
	// spurious "mode not registered" errors for modes that differ only in casing.
	modeID = strings.ToLower(strings.TrimSpace(modeID))

	if r.modeFactory == nil {
		panic(fmt.Sprintf("region %q: setMode(%q) called but no ModeFactory wired — call SetModeFactory during startup", r.name, modeID))
	}
	switchErr := func(kind modeapi.SwitchErrKind, err error) error {
		return &modeapi.SwitchError{Region: r.name, Mode: modeapi.ModeID(modeID), Kind: kind, Err: err}
	}

	// Step 2 — Construct: call the ModeFactory to build the new modeapi.ModeInstance.
	// Construction must happen before any mutation of Region state (clear, deactivate)
	// so that if the factory fails, the current mode is undisturbed and the user sees
	// no visual glitch. Without this ordering, clearing the surface first would leave
	// the display black with no mode active on factory failure.
	//
	// Panic recovery wraps the factory call because mode constructors are user-supplied
	// code (display-mode packages) that may panic on invalid config or nil dereferences.
	// Without recovery, a single buggy mode would crash the entire process rather than
	// gracefully retaining the previous mode and reporting the error.
	var newInstance modeapi.ModeInstance
	var found bool
	var constructErr error

	// The new instance gets this region's own hints and clock. The
	// clock's speed is reset to Normal first: the incoming mode applies its
	// own speed policy, and a mode without one must not inherit the previous
	// mode's slow-motion or pause. It is restored if the switch fails, so the
	// old mode keeps its pace.
	prevSpeed := r.clock.Speed()
	_ = r.clock.SetSpeed(frameclock.Normal)
	env := modeapi.Env{Region: r.name, Hints: r.textHints, Clock: r.clock, Modes: r.Modes(), Peers: r.peers,
		Sequence: func(s modeapi.Sequencer) { r.sequencer = s }}

	func() {
		defer func() {
			if rec := recover(); rec != nil {
				constructErr = switchErr(modeapi.ErrConstruct, fmt.Errorf("ModeFactory panicked: %v", rec))
			}
		}()
		newInstance, found = r.modeFactory(modeapi.ModeID(modeID), env)
	}()

	if constructErr != nil {
		// Factory panicked — retain previous instance, return error.
		_ = r.clock.SetSpeed(prevSpeed)
		return constructErr
	}

	// Step 3 — Reject unknown mode: if the factory does not recognize the mode ID,
	// bail out before any side effects. This gate must follow construction (which
	// determines "found") and precede surface clearing. If this check were skipped or
	// moved after the clear, an unrecognized mode request would wipe the display for
	// no reason, leaving the region in a visually broken state with no replacement mode.
	if !found {
		_ = r.clock.SetSpeed(prevSpeed)
		return switchErr(modeapi.ErrUnknownMode, nil)
	}

	if beforeActivate != nil {
		beforeActivate(newInstance)
	}

	// Step 4 — Wait for an earlier instance of this mode, here or in another
	// region, to finish deactivating, so the new one does not find the
	// hardware that instance held still taken.
	r.waitForDeactivation(modeID)

	// Step 5 — Activate: call Activate() on the new modeapi.ModeInstance to let it set up
	// rendering state (goroutines, timers, hardware handles). Activation must precede
	// the surface clear and old-instance deactivation so that if activation fails we
	// can fall back to the old mode with its pixels intact and without having torn it
	// down.
	//
	// Panic recovery wraps Activate because mode init code is user-supplied and may
	// panic (e.g., nil channel, out-of-bounds slice). Without recovery, a crashing
	// Activate would kill the process. With recovery, we discard the broken new
	// instance, attempt cleanup deactivation on it (also wrapped to tolerate panics
	// during teardown), retain the previous mode, and return the error.
	var activateErr error
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				activateErr = switchErr(modeapi.ErrActivate, fmt.Errorf("Activate panicked: %v", rec))
				log.Printf("%s", activateErr)
				// Attempt to deactivate the partially-initialized instance
				// in a separate recover block so a secondary panic during
				// cleanup does not mask the original error or crash the process.
				func() {
					defer func() {
						if rec2 := recover(); rec2 != nil {
							log.Printf("region %q: Deactivate panic during cleanup for mode %q: %v", r.name, modeID, rec2)
						}
					}()
					newInstance.Deactivate()
				}()
			}
		}()
		newInstance.Activate()
	}()

	if activateErr != nil {
		// Activate panicked — discard new instance, retain previous, return error.
		_ = r.clock.SetSpeed(prevSpeed)
		return activateErr
	}

	// Step 6 — Clear the surface to opaque black, only now that the new mode is
	// active: a failed activation keeps the old mode's pixels.
	r.surface.Clear(color.RGBA{0, 0, 0, 255})

	// Step 7 — Deactivate the old instance, only after the new one is active,
	// so the region is never left with no mode. It runs on its own goroutine
	// and is not waited for, so a slow teardown stalls no region.
	// An instance handed back by the factory again is not deactivated: it has
	// just been activated.
	if old := r.instance; old != nil && old != newInstance {
		r.deactivate(old, r.CurrentMode())
	}

	// Commit: store the new instance and mode ID only after all steps succeed.
	// This is the single point of state mutation, ensuring that any earlier failure
	// leaves r.instance and r.mode unchanged.
	r.instance = newInstance
	r.storeMode(modeID)

	return nil
}

// CurrentMode returns the Region's active display mode ID as a lowercase string.
// Returns an empty string if no mode has been set. Safe to call from any
// goroutine. While a RenderLoop runs, a mode change requested through the
// RegionManager shows here once the loop has applied it.
func (r *Region) CurrentMode() string {
	if p := r.mode.Load(); p != nil {
		return *p
	}
	return ""
}

// Instance returns the active modeapi.ModeInstance for this Region, or nil if no mode has
// been activated. Used by the RenderLoop to call the mode's BuildView
// during rendering.
func (r *Region) Instance() modeapi.ModeInstance {
	return r.instance
}

// Sequencer returns the region's sequencer, or nil when none is installed.
// Render goroutine only.
func (r *Region) Sequencer() modeapi.Sequencer { return r.sequencer }

// UpdateMode updates the Region's mode ID field without clearing the surface or
// stopping any instance. The modeID parameter is the new mode identifier to record.
// Only tests call it, to set up a region's mode without constructing an instance.
func (r *Region) UpdateMode(modeID string) {
	r.storeMode(modeID)
}

// HasInputFocus reports whether this Region currently receives input events.
// Only one Region at a time has input focus within a RegionManager.
func (r *Region) HasInputFocus() bool {
	return r.inputFocus
}

// SetInputFocus sets whether this Region receives input events. The focus parameter
// controls the input state: true grants focus, false removes it. The RegionManager
// coordinates focus so that only one Region is active at a time.
func (r *Region) SetInputFocus(focus bool) {
	r.inputFocus = focus
}
