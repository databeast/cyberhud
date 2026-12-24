package region

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/hardware/driver"
)

// RegionManager is the RegionManager architectural component: it owns Region
// lifecycle including allocation, constraint validation, lookup by name or index,
// mode routing, and input focus management. It operates on a VirtualDisplay to
// carve out non-overlapping Region surfaces.
type RegionManager struct {
	vd            *VirtualDisplay
	screens       []ScreenPosition // physical screens for TextHints resolution
	panelProduct  string           // normalized panel product name for TextHints propagation
	panelPPI      float64          // panel-level PPI for cascading into TextHints
	configPPI     float64          // config-level PPI override; zero means "no override"
	regions       []*Region
	byName        map[string]*Region // keyed by lowercase name
	byAlias       map[string]*Region // keyed by lowercase alias; nil until one is set
	modeValidator func(string) bool  // if nil, all modes are considered valid
	modeFactory   ModeFactory        // given to regions created by ReplaceLayout
	// activationHook runs inside every switch before Activate; see
	// SetActivationHook.
	activationHook func(r *Region, mode modeapi.ModeID, cause modeapi.SwitchCause)
	// initial records each region allocated at startup, so ResetLayout can
	// put a sliced screen back the way it started.
	initial []initialRegion

	// mu guards regions, byName and byAlias. Allocate and ReplaceLayout take it
	// exclusively; every reader takes it shared.
	mu sync.RWMutex

	// controlMu serializes mode-change requests (Switch, SetMode, Set, Next, Prev)
	// and the hand-over of regions to a running RenderLoop. See Switch.
	controlMu sync.Mutex
	// layoutQueue holds validated layout replacements waiting for the running
	// RenderLoop to apply them. Guarded by controlMu.
	layoutQueue []layoutRequest
	// gate makes a mode wait for its earlier instances to finish
	// deactivating before it activates again; shared by every region.
	gate *modeGate

	// nextRef is the last RegionRef handed out.
	nextRef atomic.Uint64

	// loopOwned is true while a RenderLoop is running over these regions.
	// Guarded by controlMu.
	loopOwned bool
	// wake nudges a running RenderLoop to apply pending mode changes now
	// rather than at its next deadline. Buffered; a send never blocks.
	wake chan struct{}
	// resumeRequested asks a paused RenderLoop to resume on its next pass
	// (RequestResume).
	resumeRequested atomic.Bool
}

// RequestResume asks a paused RenderLoop to resume, for a change to what the
// display shows that does not pass through the switch queue (a mode's policy,
// an orientation). A queued mode or layout change resumes the loop by
// itself. With no loop running, or a loop that is not paused, it does
// nothing.
func (rm *RegionManager) RequestResume() {
	rm.resumeRequested.Store(true)
	select {
	case rm.wake <- struct{}{}:
	default:
	}
}

// RegionStatus is a read-only snapshot of one region state.
type RegionStatus struct {
	Index       int
	Name        string
	Alias       string
	Controller  string
	Current     string
	Modes       []string
	Orientation driver.Orientation
}

// RegionDefinition is a static view of one region and the modes it advertises.
type RegionDefinition struct {
	Index      int
	Name       string
	Controller string
	Current    string
	Modes      []catalog.Definition
}

// NewRegionManagerWithScreens creates a RegionManager backed by the given
// VirtualDisplay and physical screen positions. The vd parameter is the framebuffer
// for Region surface allocation. The screens parameter provides hardware screen
// geometry so that Regions allocated through this manager resolve TextHints from
// hardware drivers instead of using degraded defaults.
//
// It returns an error if any screen declares no capability, the same check
// [NewVirtualDisplayFromScreens] makes, so a manager never resolves a region's
// capability from a screen that has none.
func NewRegionManagerWithScreens(vd *VirtualDisplay, screens []ScreenPosition) (*RegionManager, error) {
	for _, s := range screens {
		if !s.Capability.Valid() {
			return nil, fmt.Errorf("region manager: screen %q declares no capability", s.Name)
		}
	}
	return &RegionManager{
		vd:      vd,
		screens: screens,
		byName:  make(map[string]*Region),
		wake:    make(chan struct{}, 1),
		gate:    newModeGate(),
	}, nil
}

// SetModeValidator configures the mode validation function used by Allocate and
// mode switches. Passing nil disables validation and treats all modes as valid.
func (rm *RegionManager) SetModeValidator(validator func(string) bool) {
	rm.modeValidator = validator
}

// Allocate validates a RegionSpec and adds a new Region to the RegionManager.
// The spec parameter defines the region's name, bounds, and optional default mode.
// Returns an error if any constraint is violated (name conflict, out-of-bounds,
// overlap with existing regions, or invalid mode). The first allocated Region
// receives input focus automatically.
func (rm *RegionManager) Allocate(spec RegionSpec) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if err := rm.validateSpec(spec); err != nil {
		return err
	}

	// Create the region's surface as a sub-image view of the VD framebuffer.
	surf := surface.NewFromSubImage(rm.vd.FrameBuffer(), spec.Bounds)

	// Use NewRegionWithScreens when screens are available so that TextHints
	// resolve Capability from the actual hardware driver (e.g., ColorFast for
	// an ST7735S) instead of the DefaultTextHints fallback (MonoFast).
	var r *Region
	if len(rm.screens) > 0 {
		r = NewRegionWithScreens(spec.Name, spec.Bounds, surf, rm.screens, rm.panelProduct, rm.panelPPI, rm.configPPI)
	} else {
		r = NewRegion(spec.Name, spec.Bounds, surf)
	}
	r.controller = strings.ToLower(strings.TrimSpace(spec.Controller))
	r.modes = normalizeModeList(spec.Modes)
	r.modeFactory = rm.modeFactory
	r.gate = rm.gate
	r.peers = rm.regionInfos
	rm.assignRef(r)

	// Set default mode if specified.
	if spec.DefaultMode != "" {
		// Same canonical form SetMode stores, so CurrentMode has one spelling.
		r.storeMode(strings.ToLower(strings.TrimSpace(spec.DefaultMode)))
	}

	// First allocated region gets input focus.
	if len(rm.regions) == 0 {
		r.SetInputFocus(true)
	}

	rm.regions = append(rm.regions, r)
	rm.byName[strings.ToLower(spec.Name)] = r
	rm.initial = append(rm.initial, initialRegion{name: spec.Name, bounds: spec.Bounds, modes: r.modes})

	return nil
}

// initialRegion is a region as it was allocated at startup.
type initialRegion struct {
	name   string
	bounds image.Rectangle
	modes  []string
}

func normalizeModeList(modes []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(modes))
	for _, mode := range modes {
		mode = strings.ToLower(strings.TrimSpace(mode))
		if mode == "" {
			continue
		}
		if _, ok := seen[mode]; ok {
			continue
		}
		seen[mode] = struct{}{}
		out = append(out, mode)
	}
	return out
}

func modeAllowed(modes []string, mode string) bool {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		return false
	}
	if len(modes) == 0 {
		return true
	}
	for _, allowed := range modes {
		if allowed == mode {
			return true
		}
	}
	return false
}

func nextMode(r *Region) (string, error) { return stepMode(r, 1) }

func prevMode(r *Region) (string, error) { return stepMode(r, -1) }

// stepMode returns the allowed mode dir steps from the region's current (or
// pending) one, skipping modes the catalog keeps out of cycling.
// From a mode not in the list, next starts at the first and prev at the last.
func stepMode(r *Region, dir int) (string, error) {
	modes := r.Modes()
	if len(modes) == 0 {
		return "", fmt.Errorf("region %q has no modes", r.Name())
	}
	n := len(modes)
	current := strings.ToLower(strings.TrimSpace(r.targetMode()))
	at := -1
	if dir < 0 {
		at = n
	}
	for i, mode := range modes {
		if mode == current {
			at = i
			break
		}
	}
	for k := 1; k <= n; k++ {
		mode := modes[((at+dir*k)%n+n)%n]
		if def, ok := catalog.Describe(mode); !ok || !def.SkipCycle {
			return mode, nil
		}
	}
	return "", fmt.Errorf("region %q has no modes to step to", r.Name())
}

func regionStatus(index int, r *Region) RegionStatus {
	return RegionStatus{
		Index:       index,
		Name:        r.Name(),
		Alias:       r.Alias(),
		Controller:  r.Controller(),
		Current:     r.CurrentMode(),
		Modes:       r.Modes(),
		Orientation: r.Orientation(),
	}
}

func regionDefinition(index int, r *Region) RegionDefinition {
	return RegionDefinition{
		Index:      index,
		Name:       r.Name(),
		Controller: r.Controller(),
		Current:    r.CurrentMode(),
		Modes:      catalog.DescribeMany(r.Modes()),
	}
}

// pendingRegion tracks a region during layout validation before allocation.
type pendingRegion struct {
	name   string
	bounds image.Rectangle
}

// AllocateLayout validates and allocates an entire RegionLayout atomically.
// The layout parameter contains the set of RegionSpec values to allocate together.
// If any spec fails validation, no Regions are allocated and a combined error is
// returned. An empty layout (no specs) is treated as absent — the caller handles
// default generation.
func (rm *RegionManager) AllocateLayout(layout RegionLayout) error {
	// Empty layout is treated as absent — caller handles default generation.
	if len(layout.Specs) == 0 {
		return nil
	}

	// Validate ALL specs first, collecting errors.
	var errs []string
	// Track specs validated so far to check inter-spec overlap and name uniqueness.
	var pending []pendingRegion

	rm.mu.RLock()
	for _, spec := range layout.Specs {
		if err := rm.validateSpecWithPending(spec, pending); err != nil {
			errs = append(errs, err.Error())
		} else {
			pending = append(pending, pendingRegion{name: spec.Name, bounds: spec.Bounds})
		}
	}

	rm.mu.RUnlock()

	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}

	// All passed — allocate in order.
	for _, spec := range layout.Specs {
		if err := rm.Allocate(spec); err != nil {
			// This should not happen since we pre-validated, but handle gracefully.
			return err
		}
	}

	return nil
}

// Region returns the Region at the given zero-based index in allocation order.
// The index parameter identifies the Region positionally. Returns the Region and
// true if found, or nil and false if the index is out of range.
func (rm *RegionManager) Region(index int) (*Region, bool) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	if index < 0 || index >= len(rm.regions) {
		return nil, false
	}
	return rm.regions[index], true
}

// regionInfos describes every region in allocation order, for a mode that
// needs to know the layout (modeapi.Env.Peers).
func (rm *RegionManager) regionInfos() []modeapi.RegionInfo {
	regions := rm.Regions()
	out := make([]modeapi.RegionInfo, len(regions))
	for i, r := range regions {
		out[i] = modeapi.RegionInfo{Name: r.Name(), Mode: modeapi.ModeID(r.CurrentMode()), Modes: r.Modes()}
	}
	return out
}

// RegionByName returns the Region matching the given name or alias
// (case-insensitive lookup). The name parameter is the region identifier or
// alias to search for. A name wins over an alias. Returns the Region and true
// if found, or nil and false if no region has that name or alias.
func (rm *RegionManager) RegionByName(name string) (*Region, bool) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	key := strings.ToLower(name)
	if r, ok := rm.byName[key]; ok {
		return r, true
	}
	r, ok := rm.byAlias[key]
	return r, ok
}

// Regions returns a copy of all allocated Regions in allocation order. The returned
// slice is a shallow copy so callers cannot mutate the manager's internal list.
func (rm *RegionManager) Regions() []*Region {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	result := make([]*Region, len(rm.regions))
	copy(result, rm.regions)
	return result
}

// VirtualBounds returns the bounding rectangle of the VirtualDisplay backing this
// manager, with origin at (0,0). This is the overall coordinate space within which
// all Region bounds are placed. Returns the zero Rectangle if no VirtualDisplay is
// attached.
func (rm *RegionManager) VirtualBounds() image.Rectangle {
	if rm.vd == nil {
		return image.Rectangle{}
	}
	return rm.vd.Bounds()
}

// SetMode switches the region target names to modeID on behalf of the
// console; see [RegionManager.Switch].
func (rm *RegionManager) SetMode(target string, mode modeapi.ModeID) error {
	_, err := rm.Switch(target, mode, modeapi.CauseConsole)
	return err
}

// Set switches a region by index to the named mode and returns the selected
// mode. See [RegionManager.Switch] for when the switch takes effect.
func (rm *RegionManager) Set(index int, mode modeapi.ModeID) (modeapi.ModeID, error) {
	if _, ok := rm.Region(index); !ok {
		return "", fmt.Errorf("region %d is not configured", index)
	}
	return rm.Switch(strconv.Itoa(index), mode, modeapi.CauseConsole)
}

// Next advances a region by index to the next allowed mode and returns it,
// stepping from any change still pending so repeated calls keep advancing.
//
// Unlike Switch it does not wait: while a RenderLoop runs it queues the switch
// and returns, so a mode running on the render goroutine (cycle) may call it.
// A failure to apply the switch is logged by the loop.
func (rm *RegionManager) Next(index int) (modeapi.ModeID, error) {
	m, err := rm.step(index, nextMode)
	return modeapi.ModeID(m), err
}

// Prev moves a region by index to the previous allowed mode and returns it.
// See [RegionManager.Next].
func (rm *RegionManager) Prev(index int) (modeapi.ModeID, error) {
	m, err := rm.step(index, prevMode)
	return modeapi.ModeID(m), err
}

// Request switches the region at index to mode for cause without waiting, as
// Next does: while a RenderLoop runs it queues the switch and returns, so code
// on the render goroutine (a sequencer) may call it. A failure to apply a
// queued switch is logged by the loop.
func (rm *RegionManager) Request(index int, mode modeapi.ModeID, cause modeapi.SwitchCause) error {
	r, ok := rm.Region(index)
	if !ok {
		return fmt.Errorf("region %d is not configured", index)
	}
	target := normalizeMode(string(mode))
	if err := rm.validate(r, target, false); err != nil {
		return err
	}
	req := switchReq{mode: target, cause: cause}
	rm.controlMu.Lock()
	defer rm.controlMu.Unlock()
	if !rm.loopOwned {
		return rm.apply(r, req)
	}
	rm.queueLocked(r, &req)
	return nil
}

// Sequencer returns the sequencer of the region at index, or nil for none or
// no such region. Render goroutine only.
func (rm *RegionManager) Sequencer(index int) modeapi.Sequencer {
	r, ok := rm.Region(index)
	if !ok {
		return nil
	}
	return r.sequencer
}

// SetSequencer installs s as the sequencer of the region at index, replacing
// any other; a switch other than the sequencer's own removes it again.
// Render goroutine only.
func (rm *RegionManager) SetSequencer(index int, s modeapi.Sequencer) {
	if r, ok := rm.Region(index); ok {
		r.sequencer = s
	}
}

// TargetMode returns the mode the region at index is showing, or the one it is
// heading to when a change is pending, so a caller stepping the region twice
// in a row steps from the first request's mode.
func (rm *RegionManager) TargetMode(index int) string {
	r, ok := rm.Region(index)
	if !ok {
		return ""
	}
	return r.targetMode()
}

func (rm *RegionManager) step(index int, pick func(*Region) (string, error)) (string, error) {
	r, ok := rm.Region(index)
	if !ok {
		return "", fmt.Errorf("region %d is not configured", index)
	}
	return rm.stepRegion(r, pick)
}

// stepOnLoop is Next (delta > 0) or Prev (delta < 0) applied at once, for
// the render goroutine. It shares the choice of target with Next and Prev.
func (rm *RegionManager) stepOnLoop(r *Region, delta int, cause modeapi.SwitchCause) error {
	pick := nextMode
	if delta < 0 {
		pick = prevMode
	}
	rm.controlMu.Lock()
	target, err := pick(r)
	rm.controlMu.Unlock()
	if err != nil {
		return err
	}
	return rm.apply(r, switchReq{mode: target, cause: cause})
}

func (rm *RegionManager) stepRegion(r *Region, pick func(*Region) (string, error)) (string, error) {
	// Choosing the target and recording it must be one step, or two concurrent
	// calls both step from the same mode.
	rm.controlMu.Lock()
	defer rm.controlMu.Unlock()
	target, err := pick(r)
	if err != nil {
		return "", err
	}
	req := switchReq{mode: target, cause: modeapi.CauseConsole}
	if !rm.loopOwned {
		return target, rm.apply(r, req)
	}
	rm.queueLocked(r, &req)
	return target, nil
}

// acquireForLoop hands the regions to a starting RenderLoop: from now on mode
// changes are queued for the loop instead of applied by the caller. Taking
// controlMu waits out any change being applied inline right now.
func (rm *RegionManager) acquireForLoop() {
	rm.controlMu.Lock()
	rm.loopOwned = true
	rm.controlMu.Unlock()
}

// releaseFromLoop returns the regions to inline mode changes once the loop has
// stopped. A caller still waiting on a request gets ErrLoopStopped.
func (rm *RegionManager) releaseFromLoop() {
	rm.controlMu.Lock()
	rm.loopOwned = false
	rm.failPendingLocked()
	rm.controlMu.Unlock()
}

// CurrentMode returns the current mode for the region index.
func (rm *RegionManager) CurrentMode(index int) string {
	r, ok := rm.Region(index)
	if !ok {
		return ""
	}
	return r.CurrentMode()
}

// CurrentModeByName returns the current mode for the region matching name.
func (rm *RegionManager) CurrentModeByName(name string) string {
	r, ok := rm.RegionByName(name)
	if !ok {
		return ""
	}
	return r.CurrentMode()
}

// HasRegion reports whether a region index is configured.
func (rm *RegionManager) HasRegion(index int) bool {
	_, ok := rm.Region(index)
	return ok
}

// Status returns region snapshots in allocation order.
func (rm *RegionManager) Status() []RegionStatus {
	regions := rm.Regions()
	out := make([]RegionStatus, 0, len(regions))
	for i, r := range regions {
		out = append(out, regionStatus(i, r))
	}
	return out
}

// Definitions returns region metadata enriched with built-in mode descriptions.
func (rm *RegionManager) Definitions() []RegionDefinition {
	regions := rm.Regions()
	out := make([]RegionDefinition, 0, len(regions))
	for i, r := range regions {
		out = append(out, regionDefinition(i, r))
	}
	return out
}

// InputActiveRegion returns the Region currently receiving input events, or nil
// if no region has input focus. Part of the RegionManager's input focus management.
func (rm *RegionManager) InputActiveRegion() *Region {
	for _, r := range rm.Regions() {
		if r.HasInputFocus() {
			return r
		}
	}
	return nil
}

// SetInputFocus moves input focus to the Region identified by target, removing
// focus from all other regions. The target parameter is either a zero-based integer
// index (as a string) or a region name (case-insensitive). Returns an error if the
// target cannot be resolved.
func (rm *RegionManager) SetInputFocus(target string) error {
	r, err := rm.resolveTarget(target)
	if err != nil {
		return err
	}

	// Remove focus from all regions.
	for _, existing := range rm.Regions() {
		existing.SetInputFocus(false)
	}

	// Set focus on target.
	r.SetInputFocus(true)
	return nil
}

// resolveTarget resolves a region target string: tries integer index first, then name.
func (rm *RegionManager) resolveTarget(target string) (*Region, error) {
	// Try to parse as integer index.
	if idx, err := strconv.Atoi(target); err == nil {
		r, ok := rm.Region(idx)
		if !ok {
			return nil, fmt.Errorf("region: no region at index %d", idx)
		}
		return r, nil
	}

	// Look up by name (case-insensitive).
	r, ok := rm.RegionByName(target)
	if !ok {
		return nil, fmt.Errorf("region: no region named %q", target)
	}
	return r, nil
}

// validateSpecCore performs shared validation checks for a RegionSpec: name validation,
// name uniqueness vs existing regions, bounds dimensions, bounds containment,
// overlap vs existing regions, and mode validation.
func (rm *RegionManager) validateSpecCore(spec RegionSpec) error {
	// Validate name.
	if err := rm.validateName(spec.Name); err != nil {
		return err
	}

	// Check name uniqueness against existing regions.
	if _, exists := rm.byName[strings.ToLower(spec.Name)]; exists {
		return fmt.Errorf("region: name %q already exists", spec.Name)
	}

	// Validate bounds dimensions.
	if spec.Bounds.Dx() < 1 || spec.Bounds.Dy() < 1 {
		return fmt.Errorf("region %q: bounds must have width >= 1 and height >= 1", spec.Name)
	}

	// Validate bounds within VD.
	if !spec.Bounds.In(rm.vd.Bounds()) {
		return fmt.Errorf("region %q: bounds %v extend outside virtual display %v", spec.Name, spec.Bounds, rm.vd.Bounds())
	}

	// Validate no overlap with existing regions.
	for _, existing := range rm.regions {
		if !spec.Bounds.Intersect(existing.Bounds()).Empty() {
			return fmt.Errorf("region %q: bounds %v overlap with existing region %q at %v", spec.Name, spec.Bounds, existing.Name(), existing.Bounds())
		}
	}

	// Validate mode if specified and validator is set.
	if spec.DefaultMode != "" && rm.modeValidator != nil && !rm.modeValidator(normalizeMode(spec.DefaultMode)) {
		return fmt.Errorf("region %q: display mode %q is not registered", spec.Name, spec.DefaultMode)
	}
	if spec.DefaultMode != "" && !modeAllowed(normalizeModeList(spec.Modes), spec.DefaultMode) {
		return fmt.Errorf("region %q: display mode %q is not allowed", spec.Name, spec.DefaultMode)
	}

	return nil
}

// validateSpec validates a RegionSpec against constraints and existing regions.
func (rm *RegionManager) validateSpec(spec RegionSpec) error {
	return rm.validateSpecCore(spec)
}

// validateSpecWithPending validates a spec against both existing regions AND pending specs
// (used during atomic layout validation).
func (rm *RegionManager) validateSpecWithPending(spec RegionSpec, pending []pendingRegion) error {
	if err := rm.validateSpecCore(spec); err != nil {
		return err
	}

	// Check name uniqueness against pending specs.
	for _, p := range pending {
		if strings.EqualFold(p.name, spec.Name) {
			return fmt.Errorf("region: name %q already exists", spec.Name)
		}
	}

	// Validate no overlap with pending specs.
	for _, p := range pending {
		if !spec.Bounds.Intersect(p.bounds).Empty() {
			return fmt.Errorf("region %q: bounds %v overlap with existing region %q at %v", spec.Name, spec.Bounds, p.name, p.bounds)
		}
	}

	return nil
}

// validateName checks the name constraints (1-64 chars, non-empty).
func (rm *RegionManager) validateName(name string) error {
	if name == "" {
		return fmt.Errorf("region: name must be 1-64 characters, got empty string")
	}
	if len(name) > 64 {
		return fmt.Errorf("region: name %q exceeds 64 character limit", name)
	}
	// resolveTarget reads anything that parses as an integer as an index, so a
	// region with such a name could never be addressed by it.
	if _, err := strconv.Atoi(name); err == nil {
		return fmt.Errorf("region: name %q is numeric and would be ambiguous with a region index", name)
	}
	return nil
}
