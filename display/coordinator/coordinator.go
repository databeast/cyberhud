package coordinator

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/driver"
)

// Region describes a logical display region and its advertised modes.
type Region struct {
	Index      int
	Name       string
	Controller string
	Modes      []string
	Default    string
}

// RegionStatus is a read-only snapshot of one region state.
type RegionStatus struct {
	Index      int
	Name       string
	Alias      string
	Controller string
	Current    string
	Modes      []string
	// Orientation is how the region's content is turned. Empty until the State
	// is bound to a live RegionManager.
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

// RegionGeometry describes one region's placement within the virtual display, in
// virtual-display pixel coordinates. X/Y are the top-left origin; W/H are the
// dimensions.
type RegionGeometry struct {
	Index int
	Name  string
	Alias string
	X     int
	Y     int
	W     int
	H     int
}

// Geometry is the placement of all regions within the overall virtual display.
// VirtualW/VirtualH are the total virtual-display dimensions in pixels; Regions
// lists each region's rectangle in those coordinates. Geometry is only available
// once the State is bound to a live RegionManager; before binding, Regions is empty
// and VirtualW/VirtualH are zero.
type Geometry struct {
	VirtualW int
	VirtualH int
	Regions  []RegionGeometry
}

type regionState struct {
	name       string
	controller string
	modes      []string
	current    int
}

// State stores per-region display mode state and supports remote control.
type State struct {
	mu      sync.RWMutex
	rm      *region.RegionManager
	fp      *region.FlushPath
	pending map[string]driver.Orientation // lowercased screen name → orientation waiting for a restart
	regions map[int]regionState
}

// NewState creates a mode state and optionally initialises it with regions.
func NewState(regions ...Region) *State {
	s := &State{}
	s.Reset(regions)
	return s
}

// Bind attaches the live region manager owned by the daemon.
//
// Once bound, read/write operations delegate to the region manager instead of
// the local compatibility snapshot.
func (s *State) Bind(rm *region.RegionManager) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rm = rm
}

// Reset replaces all known regions and mode state.
// It uses "dashboard" as the fallback mode for regions with no configured modes.
// Like [State.ResetWithFallback], it also detaches any region manager attached
// with [State.Bind]; the State then answers from the new snapshot until it is
// bound again.
func (s *State) Reset(regions []Region) {
	s.ResetWithFallback(regions, "dashboard")
}

// ResetWithFallback replaces all known regions and mode state.
// fallbackMode is used when a region has zero configured modes; it is
// normalized (lowercased, trimmed) like every other mode.
//
// ResetWithFallback also detaches any region manager attached with
// [State.Bind]. The expected order is Reset first, then Bind. Calling Reset on
// a bound State silently reverts reads and writes to the local snapshot, so
// callers that reset after binding must call Bind again.
func (s *State) ResetWithFallback(regions []Region, fallbackMode string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rm = nil
	s.fp = nil
	s.pending = nil

	next := make(map[int]regionState, len(regions))
	for _, p := range regions {
		if p.Index < 0 {
			continue
		}
		modes := normalizeModes(p.Modes)
		if len(modes) == 0 {
			// Normalized like every other stored mode, or Set could never match it.
			modes = normalizeModes([]string{fallbackMode})
		}
		cur := 0
		if idx := findModeIndex(modes, p.Default); idx >= 0 {
			cur = idx
		}
		next[p.Index] = regionState{
			name:       strings.TrimSpace(p.Name),
			controller: strings.ToLower(strings.TrimSpace(p.Controller)),
			modes:      modes,
			current:    cur,
		}
	}
	s.regions = next
}

// CurrentMode returns the current mode for region index.
func (s *State) CurrentMode(index int) string {
	if rm := s.manager(); rm != nil {
		return rm.CurrentMode(index)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.regions[index]
	if !ok || len(p.modes) == 0 {
		return ""
	}
	if p.current < 0 || p.current >= len(p.modes) {
		return ""
	}
	return p.modes[p.current]
}

// CurrentModeByName returns the current mode for the region matching name
// (case-insensitive). Returns "" if no region has that name.
func (s *State) CurrentModeByName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return ""
	}
	if rm := s.manager(); rm != nil {
		return rm.CurrentModeByName(name)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.regions {
		if strings.EqualFold(p.name, name) {
			if p.current < 0 || p.current >= len(p.modes) {
				return ""
			}
			return p.modes[p.current]
		}
	}
	return ""
}

// Region returns a snapshot for a single region.
func (s *State) Region(index int) (RegionStatus, bool) {
	if rm := s.manager(); rm != nil {
		reg, ok := rm.Region(index)
		if !ok {
			return RegionStatus{}, false
		}
		return RegionStatus{
			Index:      index,
			Name:       reg.Name(),
			Alias:      reg.Alias(),
			Controller: reg.Controller(),
			Current:    reg.CurrentMode(),
			Modes:      reg.Modes(),
		}, true
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.regions[index]
	if !ok {
		return RegionStatus{}, false
	}
	return regionStatus(index, p), true
}

// HasRegion reports whether a region index is configured.
func (s *State) HasRegion(index int) bool {
	if rm := s.manager(); rm != nil {
		return rm.HasRegion(index)
	}
	_, ok := s.Region(index)
	return ok
}

// HasRegionName reports whether a region has the given name or alias
// (case-insensitive).
func (s *State) HasRegionName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return false
	}
	if rm := s.manager(); rm != nil {
		_, ok := rm.RegionByName(name)
		return ok
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.regions {
		if strings.EqualFold(p.name, name) {
			return true
		}
	}
	return false
}

// Set changes region mode by name and returns the selected mode.
func (s *State) Set(index int, mode string) (string, error) {
	if rm := s.manager(); rm != nil {
		return rm.Set(index, mode)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.regions[index]
	if !ok {
		return "", fmt.Errorf("region %d is not configured", index)
	}
	i := findModeIndex(p.modes, mode)
	if i < 0 {
		return "", fmt.Errorf("unsupported mode %q for region %d", mode, index)
	}
	p.current = i
	s.regions[index] = p
	return p.modes[p.current], nil
}

// Next advances to the next mode and wraps around.
func (s *State) Next(index int) (string, error) {
	if rm := s.manager(); rm != nil {
		return rm.Next(index)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.regions[index]
	if !ok {
		return "", fmt.Errorf("region %d is not configured", index)
	}
	if len(p.modes) == 0 {
		return "", fmt.Errorf("region %d has no modes", index)
	}
	p.current = (p.current + 1) % len(p.modes)
	s.regions[index] = p
	return p.modes[p.current], nil
}

// Prev moves to the previous mode and wraps around.
func (s *State) Prev(index int) (string, error) {
	if rm := s.manager(); rm != nil {
		return rm.Prev(index)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.regions[index]
	if !ok {
		return "", fmt.Errorf("region %d is not configured", index)
	}
	if len(p.modes) == 0 {
		return "", fmt.Errorf("region %d has no modes", index)
	}
	p.current--
	if p.current < 0 {
		p.current = len(p.modes) - 1
	}
	s.regions[index] = p
	return p.modes[p.current], nil
}

// Status returns region snapshots in ascending index order.
func (s *State) Status() []RegionStatus {
	if rm := s.manager(); rm != nil {
		live := rm.Status()
		out := make([]RegionStatus, 0, len(live))
		for _, st := range live {
			out = append(out, RegionStatus{
				Index:       st.Index,
				Name:        st.Name,
				Alias:       st.Alias,
				Controller:  st.Controller,
				Current:     st.Current,
				Modes:       append([]string(nil), st.Modes...),
				Orientation: st.Orientation,
			})
		}
		return out
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	idxs := make([]int, 0, len(s.regions))
	for idx := range s.regions {
		idxs = append(idxs, idx)
	}
	sort.Ints(idxs)
	out := make([]RegionStatus, 0, len(idxs))
	for _, idx := range idxs {
		out = append(out, regionStatus(idx, s.regions[idx]))
	}
	return out
}

// Definitions returns region metadata enriched with built-in mode descriptions.
func (s *State) Definitions() []RegionDefinition {
	if rm := s.manager(); rm != nil {
		live := rm.Definitions()
		out := make([]RegionDefinition, 0, len(live))
		for _, def := range live {
			out = append(out, RegionDefinition{
				Index:      def.Index,
				Name:       def.Name,
				Controller: def.Controller,
				Current:    def.Current,
				Modes:      append([]catalog.Definition(nil), def.Modes...),
			})
		}
		return out
	}
	statuses := s.Status()
	out := make([]RegionDefinition, 0, len(statuses))
	for _, st := range statuses {
		out = append(out, RegionDefinition{
			Index:      st.Index,
			Name:       st.Name,
			Controller: st.Controller,
			Current:    st.Current,
			Modes:      catalog.DescribeMany(st.Modes),
		})
	}
	return out
}

// Geometry returns the virtual-display dimensions and each region's placement
// rectangle, in virtual-display pixel coordinates. Geometry is sourced from the
// live RegionManager; if the State is not yet bound to one, it returns a zero-value
// Geometry (zero dimensions, no regions), because the pre-bind compatibility
// snapshot carries no bounds.
func (s *State) Geometry() Geometry {
	rm := s.manager()
	if rm == nil {
		return Geometry{}
	}
	vb := rm.VirtualBounds()
	regions := rm.Regions()
	out := Geometry{
		VirtualW: vb.Dx(),
		VirtualH: vb.Dy(),
		Regions:  make([]RegionGeometry, 0, len(regions)),
	}
	for i, r := range regions {
		b := r.Bounds()
		out.Regions = append(out.Regions, RegionGeometry{
			Index: i,
			Name:  r.Name(),
			Alias: r.Alias(),
			X:     b.Min.X,
			Y:     b.Min.Y,
			W:     b.Dx(),
			H:     b.Dy(),
		})
	}
	return out
}

// Screens lists the panel's physical screens and their sizes. It is empty
// until the State is bound to a live RegionManager.
func (s *State) Screens() []region.ScreenInfo {
	if rm := s.manager(); rm != nil {
		return rm.Screens()
	}
	return nil
}

// ApplyPreset replaces the regions of the named screen with the panes of a
// layout preset. The "1-full" preset returns the screen to its single starting
// region ([region.RegionManager.ResetLayout]). See [region.RegionManager.ReplaceLayout] for what happens to
// the old regions and when the change takes effect. It returns an error until
// the State is bound to a live RegionManager.
func (s *State) ApplyPreset(screen string, preset region.Preset) error {
	rm := s.manager()
	if rm == nil {
		return fmt.Errorf("the display is not running, so there is no layout to change")
	}
	screens := rm.Screens()
	names := make([]string, 0, len(screens))
	for _, sc := range screens {
		names = append(names, sc.Name)
		if !strings.EqualFold(sc.Name, strings.TrimSpace(screen)) {
			continue
		}
		if preset == region.PresetFull {
			return rm.ResetLayout(sc.Name)
		}
		slices, err := region.SlicesFromPreset(preset, sc.Size)
		if err != nil {
			return err
		}
		return rm.ReplaceLayout(sc.Name, slices)
	}
	return fmt.Errorf("no screen named %q; available: %s", screen, strings.Join(names, ", "))
}

// Layouts returns the current layout of every sliced screen in config form.
// See [region.RegionManager.Layouts]. It is nil until the State is bound to a
// live RegionManager.
func (s *State) Layouts() map[string][]region.SliceConfig {
	if rm := s.manager(); rm != nil {
		return rm.Layouts()
	}
	return nil
}

func (s *State) manager() *region.RegionManager {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rm
}
