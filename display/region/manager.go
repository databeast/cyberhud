package region

import (
	"fmt"
	"image"
	"log"
	"strconv"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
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
	// initial records each region allocated at startup, so ResetLayout can
	// put a sliced screen back the way it started.
	initial []initialRegion

	// mu guards regions, byName and byAlias. Allocate and ReplaceLayout take it
	// exclusively; every reader takes it shared.
	mu sync.RWMutex

	// controlMu serializes mode-change requests (SetMode, Set, Next, Prev) and
	// the hand-over of regions to a running RenderLoop. See SetMode.
	controlMu sync.Mutex
	// layoutQueue holds validated layout replacements waiting for the running
	// RenderLoop to apply them. Guarded by controlMu.
	layoutQueue []layoutRequest
	// loopOwned is true while a RenderLoop is running over these regions.
	// Guarded by controlMu.
	loopOwned bool
	// wake nudges a running RenderLoop to apply pending mode changes now
	// rather than at its next deadline. Buffered; a send never blocks.
	wake chan struct{}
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

// NewRegionManager creates a RegionManager backed by the given VirtualDisplay.
// The vd parameter is the framebuffer from which Region surfaces will be carved as
// zero-copy sub-images. The returned manager has no regions allocated and no mode
// validator configured (all modes are accepted by default).
func NewRegionManager(vd *VirtualDisplay) *RegionManager {
	return &RegionManager{
		vd:     vd,
		byName: make(map[string]*Region),
		wake:   make(chan struct{}, 1),
	}
}

// NewRegionManagerWithScreens creates a RegionManager backed by the given
// VirtualDisplay and physical screen positions. The vd parameter is the framebuffer
// for Region surface allocation. The screens parameter provides hardware screen
// geometry so that Regions allocated through this manager resolve TextHints from
// hardware drivers instead of using degraded defaults.
func NewRegionManagerWithScreens(vd *VirtualDisplay, screens []ScreenPosition) *RegionManager {
	return &RegionManager{
		vd:      vd,
		screens: screens,
		byName:  make(map[string]*Region),
		wake:    make(chan struct{}, 1),
	}
}

// SetModeValidator configures the mode validation function used by Allocate and
// SetMode. Passing nil disables validation and treats all modes as valid.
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

func nextMode(r *Region) (string, error) {
	modes := r.Modes()
	if len(modes) == 0 {
		return "", fmt.Errorf("region %q has no modes", r.Name())
	}
	current := strings.ToLower(strings.TrimSpace(r.targetMode()))
	for i, mode := range modes {
		if mode == current {
			return modes[(i+1)%len(modes)], nil
		}
	}
	return modes[0], nil
}

func prevMode(r *Region) (string, error) {
	modes := r.Modes()
	if len(modes) == 0 {
		return "", fmt.Errorf("region %q has no modes", r.Name())
	}
	current := strings.ToLower(strings.TrimSpace(r.targetMode()))
	for i, mode := range modes {
		if mode == current {
			if i == 0 {
				return modes[len(modes)-1], nil
			}
			return modes[i-1], nil
		}
	}
	return modes[len(modes)-1], nil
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

// SetMode changes the active display mode for a Region identified by target.
// The target parameter is either a zero-based integer index (as a string) or a
// region name (case-insensitive). The modeID parameter is the display mode
// identifier to activate. Returns an error if the target cannot be resolved, the
// mode is not registered (when a modeValidator is configured), or it is outside
// the region's allowed modes.
//
// # Threading
//
// SetMode, Set, Next and Prev are the control surface used from other
// goroutines (the console, the coordinator, ModeSwitch). A Region's instance and
// surface belong to whoever renders it, so these never swap the instance
// underneath a running RenderLoop:
//
//   - With no RenderLoop running (startup, tests, tools), the change is applied
//     immediately and a failure to construct or activate the mode is returned.
//   - While a RenderLoop runs, the change is validated, recorded as pending and
//     the loop is woken; the loop applies it on its own goroutine before its next
//     render. The call returns once the request is recorded, so CurrentMode shows
//     the new mode only after the loop has applied it, and a failure to construct
//     or activate the mode is logged by the loop instead of returned.
//
// Pending requests do not block, so code already running on the render
// goroutine (a mode advancing its own region, the boot transition) may call
// these safely.
func (rm *RegionManager) SetMode(target string, modeID string) error {
	r, err := rm.resolveTarget(target)
	if err != nil {
		return err
	}

	// Validate mode exists.
	if rm.modeValidator != nil && !rm.modeValidator(modeID) {
		return fmt.Errorf("region %q: display mode %q is not registered", r.Name(), modeID)
	}
	if !modeAllowed(r.modes, modeID) {
		return fmt.Errorf("region %q: display mode %q is not allowed", r.Name(), modeID)
	}

	rm.controlMu.Lock()
	defer rm.controlMu.Unlock()
	return rm.changeModeLocked(r, modeID)
}

// changeModeLocked applies modeID now, or records it for the running loop.
// controlMu must be held.
func (rm *RegionManager) changeModeLocked(r *Region, modeID string) error {
	if !rm.loopOwned {
		return r.SetMode(modeID)
	}
	modeID = strings.ToLower(strings.TrimSpace(modeID))
	r.pending.Store(&modeID)
	select {
	case rm.wake <- struct{}{}:
	default: // a wake-up is already queued
	}
	return nil
}

// Set switches a region by index to the named mode and returns the selected
// mode. See [RegionManager.SetMode] for when the switch takes effect.
func (rm *RegionManager) Set(index int, modeID string) (string, error) {
	if _, ok := rm.Region(index); !ok {
		return "", fmt.Errorf("region %d is not configured", index)
	}
	if err := rm.SetMode(strconv.Itoa(index), modeID); err != nil {
		return "", err
	}
	return strings.ToLower(strings.TrimSpace(modeID)), nil
}

// Next advances a region by index to the next allowed mode and returns it,
// stepping from any change still pending so repeated calls keep advancing.
// See [RegionManager.SetMode] for when the switch takes effect.
func (rm *RegionManager) Next(index int) (string, error) {
	return rm.step(index, nextMode)
}

// Prev moves a region by index to the previous allowed mode and returns it.
// See [RegionManager.Next].
func (rm *RegionManager) Prev(index int) (string, error) {
	return rm.step(index, prevMode)
}

func (rm *RegionManager) step(index int, pick func(*Region) (string, error)) (string, error) {
	r, ok := rm.Region(index)
	if !ok {
		return "", fmt.Errorf("region %d is not configured", index)
	}
	// Choosing the target and recording it must be one step, or two concurrent
	// calls both step from the same mode.
	rm.controlMu.Lock()
	defer rm.controlMu.Unlock()
	target, err := pick(r)
	if err != nil {
		return "", err
	}
	if err := rm.changeModeLocked(r, target); err != nil {
		return "", err
	}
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
// stopped. Requests still pending are left for whoever renders next.
func (rm *RegionManager) releaseFromLoop() {
	rm.controlMu.Lock()
	rm.loopOwned = false
	rm.controlMu.Unlock()
}

// applyPendingModes performs every queued mode change. It must run on the
// render goroutine. It returns the regions whose mode changed, so the loop can
// render them straight away.
func (rm *RegionManager) applyPendingModes() []*Region {
	var changed []*Region
	for _, r := range rm.Regions() {
		p := r.pending.Load()
		if p == nil {
			continue
		}
		if *p != r.CurrentMode() || r.Instance() == nil {
			if err := r.SetMode(*p); err != nil {
				log.Printf("region %q: requested mode %q could not be applied: %v", r.Name(), *p, err)
			} else {
				changed = append(changed, r)
			}
		}
		// Clear the request only if no newer one replaced it meanwhile; a newer
		// one has its own wake-up queued and is applied next pass.
		r.pending.CompareAndSwap(p, nil)
	}
	return changed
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
	if spec.DefaultMode != "" && rm.modeValidator != nil && !rm.modeValidator(spec.DefaultMode) {
		return fmt.Errorf("region %q: display mode %q is not registered", spec.Name, spec.DefaultMode)
	}
	if spec.DefaultMode != "" && !modeAllowed(spec.Modes, spec.DefaultMode) {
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
