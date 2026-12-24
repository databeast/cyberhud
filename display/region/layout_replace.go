package region

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"regexp"
	"strings"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/hardware/driver"
)

// maxSlices bounds how many regions one screen can be sliced into.
const maxSlices = 64

// aliasRe matches a valid region alias. It is the surface-name grammar of
// package regionid. It has no dot, so an alias can never be read as a
// <surface>.<index> region ID, and it starts with a letter, so it can never be
// read as a bare region index.
var aliasRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Slice describes one region of a replacement layout for a single screen.
type Slice struct {
	// Alias is an optional extra name for the region, usable wherever a region
	// is addressed. It must match [a-z][a-z0-9-]*, be at most 64 characters, and
	// be unique across the panel.
	Alias string
	// Bounds is the region's rectangle in screen-local coordinates, with the
	// origin at the screen's top-left corner.
	Bounds image.Rectangle
	// Mode is the mode the region starts in. Empty leaves it blank, except for
	// the first region, which then carries on the mode of the screen's previous
	// first region.
	Mode string
	// Modes optionally restricts the modes this region may use. Empty inherits
	// the allowed modes of the screen's previous first region.
	Modes []string
	// Orientation turns the region's content clockwise within Bounds. Empty
	// is normal. cw and ccw make the mode lay out for the swapped shape.
	Orientation driver.Orientation
}

// ScreenInfo identifies one physical screen of the panel and its size.
type ScreenInfo struct {
	Name string
	Size image.Point
}

// SlicesFromPreset returns the slices of a preset for a screen of the given
// size. The slices carry no alias.
func SlicesFromPreset(p Preset, size image.Point) ([]Slice, error) {
	rects, err := p.Rects(size)
	if err != nil {
		return nil, err
	}
	out := make([]Slice, len(rects))
	for i, r := range rects {
		out[i] = Slice{Bounds: r}
	}
	return out, nil
}

// layoutRequest is a validated layout replacement waiting to be applied.
type layoutRequest struct {
	screen ScreenPosition
	slices []Slice
	// reset puts the screen back to the region it started with (see
	// ResetLayout) instead of slicing it.
	reset *initialRegion
}

// Screens lists the panel's physical screens in index order.
func (rm *RegionManager) Screens() []ScreenInfo {
	out := make([]ScreenInfo, 0, len(rm.screens))
	for _, s := range rm.screens {
		out = append(out, ScreenInfo{Name: s.Name, Size: image.Pt(s.Bounds.Dx(), s.Bounds.Dy())})
	}
	return out
}

func (rm *RegionManager) screenByName(name string) (ScreenPosition, bool) {
	name = strings.TrimSpace(name)
	for _, s := range rm.screens {
		if strings.EqualFold(s.Name, name) {
			return s, true
		}
	}
	return ScreenPosition{}, false
}

func (rm *RegionManager) unknownScreen(name string) error {
	names := make([]string, 0, len(rm.screens))
	for _, s := range rm.screens {
		names = append(names, s.Name)
	}
	return fmt.Errorf("region: no screen named %q; available: %s", name, strings.Join(names, ", "))
}

// SetModeFactory sets the ModeFactory for every current region and for every
// region a later [RegionManager.ReplaceLayout] creates.
func (rm *RegionManager) SetModeFactory(factory ModeFactory) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.modeFactory = factory
	for _, r := range rm.regions {
		r.SetModeFactory(factory)
	}
}

// ReplaceLayout discards every region on the named screen and defines the
// given slices in their place, named <screen>.0, <screen>.1 and so on in slice
// order. Regions on other screens are untouched.
//
// A slice with a Mode starts in that mode. The first new region, if its slice
// names no mode, takes over the mode the screen's previous first region was
// showing, so the screen does not go blank. Every other new region without a
// mode renders blank until one is set. Input focus moves to the first new
// region if a replaced region had it.
//
// The slices are validated before anything changes: each must be non-empty,
// lie inside the screen and not overlap another, and every alias must be
// valid and unique. An invalid layout returns an error and leaves the screen
// as it was.
//
// # Threading
//
// Like [RegionManager.SetMode], the swap is applied immediately when no
// RenderLoop is running. While one runs, the validated request is queued, the
// loop is woken, and the loop applies it on its own goroutine between frames,
// so nothing replaces a region while it is being rendered. The call returns
// once the request is queued.
func (rm *RegionManager) ReplaceLayout(screen string, slices []Slice) error {
	scr, ok := rm.screenByName(screen)
	if !ok {
		return rm.unknownScreen(screen)
	}
	if err := rm.validateSlices(scr, slices); err != nil {
		return err
	}
	return rm.submitLayout(layoutRequest{screen: scr, slices: append([]Slice(nil), slices...)})
}

// ResetLayout undoes any split of the named screen: its regions are replaced
// by the single region the screen started with, under that region's original
// name and allowed modes, in normal orientation. It shows the mode the
// screen's first region was showing. The screen then has no layout of its own,
// so [RegionManager.Layouts] leaves it out and "freeze layout" drops it from
// the config. Resetting a screen that was never split restarts its mode.
//
// It takes effect the way [RegionManager.ReplaceLayout] does.
func (rm *RegionManager) ResetLayout(screen string) error {
	scr, ok := rm.screenByName(screen)
	if !ok {
		return rm.unknownScreen(screen)
	}
	rm.mu.RLock()
	var orig *initialRegion
	for _, ir := range rm.initial {
		if ir.bounds.In(scr.Bounds) {
			orig = &ir
			break
		}
	}
	rm.mu.RUnlock()
	if orig == nil {
		return fmt.Errorf("region: screen %q has no starting region to return to", scr.Name)
	}
	local := orig.bounds.Sub(scr.Bounds.Min)
	return rm.submitLayout(layoutRequest{screen: scr, slices: []Slice{{Bounds: local}}, reset: orig})
}

// submitLayout applies a validated request now, or queues it for the running
// RenderLoop.
func (rm *RegionManager) submitLayout(req layoutRequest) error {
	rm.controlMu.Lock()
	defer rm.controlMu.Unlock()
	if !rm.loopOwned {
		_, err := rm.applyLayout(req)
		return err
	}
	rm.layoutQueue = append(rm.layoutQueue, req)
	select {
	case rm.wake <- struct{}{}:
	default: // a wake-up is already queued
	}
	return nil
}

// validateSlices checks a replacement layout for one screen.
func (rm *RegionManager) validateSlices(scr ScreenPosition, slices []Slice) error {
	if len(slices) == 0 {
		return fmt.Errorf("region: layout for screen %q has no regions", scr.Name)
	}
	if len(slices) > maxSlices {
		return fmt.Errorf("region: layout for screen %q has %d regions, the limit is %d", scr.Name, len(slices), maxSlices)
	}
	local := image.Rect(0, 0, scr.Bounds.Dx(), scr.Bounds.Dy())

	rm.mu.RLock()
	defer rm.mu.RUnlock()

	seen := map[string]struct{}{}
	for i, s := range slices {
		if s.Bounds.Dx() < 1 || s.Bounds.Dy() < 1 {
			return fmt.Errorf("region: slice %d: bounds %v must have width >= 1 and height >= 1", i, s.Bounds)
		}
		if !s.Bounds.In(local) {
			return fmt.Errorf("region: slice %d: bounds %v extend outside screen %q (%v)", i, s.Bounds, scr.Name, local)
		}
		for j := 0; j < i; j++ {
			if !s.Bounds.Intersect(slices[j].Bounds).Empty() {
				return fmt.Errorf("region: slice %d: bounds %v overlap slice %d at %v", i, s.Bounds, j, slices[j].Bounds)
			}
		}
		if rm.modeValidator != nil {
			for _, m := range s.Modes {
				if !rm.modeValidator(m) {
					return fmt.Errorf("region: slice %d: display mode %q is not registered", i, m)
				}
			}
			if s.Mode != "" && !rm.modeValidator(s.Mode) {
				return fmt.Errorf("region: slice %d: display mode %q is not registered", i, s.Mode)
			}
		}
		if s.Mode != "" && len(s.Modes) > 0 && !modeAllowed(normalizeModeList(s.Modes), s.Mode) {
			return fmt.Errorf("region: slice %d: display mode %q is not in its modes list", i, s.Mode)
		}
		if s.Orientation != "" {
			if _, err := driver.ParseOrientation(string(s.Orientation)); err != nil {
				return fmt.Errorf("region: slice %d: %w", i, err)
			}
		}
		if s.Alias == "" {
			continue
		}
		alias := strings.ToLower(s.Alias)
		if len(alias) > 64 || !aliasRe.MatchString(alias) {
			return fmt.Errorf("region: slice %d: alias %q must match [a-z][a-z0-9-]* and be at most 64 characters", i, s.Alias)
		}
		if _, dup := seen[alias]; dup {
			return fmt.Errorf("region: slice %d: alias %q is used twice", i, s.Alias)
		}
		seen[alias] = struct{}{}
		for _, screen := range rm.screens {
			if strings.EqualFold(screen.Name, alias) {
				return fmt.Errorf("region: slice %d: alias %q is the name of a screen", i, s.Alias)
			}
		}
		if r, taken := rm.byName[alias]; taken && !r.bounds.In(scr.Bounds) {
			return fmt.Errorf("region: slice %d: alias %q is already the name of region %q", i, s.Alias, r.name)
		}
		if r, taken := rm.byAlias[alias]; taken && !r.bounds.In(scr.Bounds) {
			return fmt.Errorf("region: slice %d: alias %q is already used by region %q", i, s.Alias, r.name)
		}
	}
	return nil
}

// applyLayout swaps a screen's regions for the request's slices and returns
// the regions it removed. It must run where nothing else renders or changes
// the regions: inline when no RenderLoop is running, otherwise on the render
// goroutine.
func (rm *RegionManager) applyLayout(req layoutRequest) ([]*Region, error) {
	scr := req.screen

	rm.mu.RLock()
	var removed []*Region
	for _, r := range rm.regions {
		if r.bounds.In(scr.Bounds) {
			removed = append(removed, r)
		}
	}
	factory := rm.modeFactory
	rm.mu.RUnlock()

	// The first new region carries on what the previous first region was
	// showing, and every new region keeps its allowed modes, unless the slice
	// names its own.
	var inherit string
	var allowed []string
	controller := strings.ToLower(strings.TrimSpace(scr.Controller))
	hadFocus := false
	for i, r := range removed {
		if i == 0 {
			inherit = r.targetMode()
			allowed = r.Modes()
			controller = r.controller
		}
		if r.HasInputFocus() {
			hadFocus = true
		}
	}

	// Retire the old instances before building new ones. Their Deactivate
	// runs in the background; a new region starting the same mode waits for
	// it (modeGate), so it never runs on, or under, a freshly activated one.
	for _, r := range removed {
		r.retire()
	}

	// Blank the whole screen so a new region with no mode starts black and no
	// pixel of a removed region survives.
	draw.Draw(rm.vd.FrameBuffer(), scr.Bounds, image.NewUniform(color.RGBA{A: 255}), image.Point{}, draw.Src)

	fresh := make([]*Region, 0, len(req.slices))
	for i, s := range req.slices {
		abs := s.Bounds.Add(scr.Bounds.Min)
		surf := surface.NewFromSubImage(rm.vd.FrameBuffer(), abs)
		name := fmt.Sprintf("%s.%d", scr.Name, i)
		if req.reset != nil {
			name = req.reset.name
		}
		r := NewRegionWithScreens(name, abs, surf, rm.screens, rm.panelProduct, rm.panelPPI, rm.configPPI)
		if o, err := driver.ParseOrientation(string(s.Orientation)); err == nil {
			r.turn(o)
		}
		r.controller = controller
		r.alias = strings.ToLower(s.Alias)
		r.sliced = req.reset == nil
		r.modes = allowed
		if req.reset != nil {
			r.modes = req.reset.modes
		}
		if len(s.Modes) > 0 {
			r.modes = normalizeModeList(s.Modes)
			r.ownModes = true
		}
		r.modeFactory = factory
		r.gate = rm.gate
		r.peers = rm.regionInfos
		rm.assignRef(r)
		mode := strings.ToLower(strings.TrimSpace(s.Mode))
		if mode == "" && i == 0 {
			mode = inherit
		}
		if mode != "" && factory != nil {
			if !modeAllowed(r.modes, mode) {
				log.Printf("region %q: mode %q is not allowed here; leaving it blank", r.name, mode)
			} else if err := rm.apply(r, switchReq{mode: mode, cause: modeapi.CauseLayout}); err != nil {
				log.Printf("region %q: could not start mode %q: %v", r.name, mode, err)
			}
		}
		fresh = append(fresh, r)
	}

	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.byAlias == nil {
		rm.byAlias = make(map[string]*Region)
	}
	kept := make([]*Region, 0, len(rm.regions))
	insertAt := -1
	for _, r := range rm.regions {
		if !r.bounds.In(scr.Bounds) {
			kept = append(kept, r)
			continue
		}
		if insertAt < 0 {
			insertAt = len(kept)
		}
		delete(rm.byName, strings.ToLower(r.name))
		if r.alias != "" {
			delete(rm.byAlias, r.alias)
		}
	}
	if insertAt < 0 {
		insertAt = len(kept)
	}
	next := make([]*Region, 0, len(kept)+len(fresh))
	next = append(next, kept[:insertAt]...)
	next = append(next, fresh...)
	next = append(next, kept[insertAt:]...)
	rm.regions = next
	for _, r := range fresh {
		rm.byName[strings.ToLower(r.name)] = r
		if r.alias != "" {
			rm.byAlias[r.alias] = r
		}
	}
	if hadFocus {
		for _, r := range rm.regions {
			r.SetInputFocus(false)
		}
		fresh[0].SetInputFocus(true)
	}
	return removed, nil
}

// applyPendingLayouts applies every queued layout replacement. It must run on
// the render goroutine. It returns the regions that were removed, and whether
// any layout changed.
func (rm *RegionManager) applyPendingLayouts() ([]*Region, bool) {
	rm.controlMu.Lock()
	queue := rm.layoutQueue
	rm.layoutQueue = nil
	rm.controlMu.Unlock()

	var removed []*Region
	for _, req := range queue {
		gone, err := rm.applyLayout(req)
		if err != nil {
			log.Printf("region: layout for screen %q could not be applied: %v", req.screen.Name, err)
			continue
		}
		removed = append(removed, gone...)
	}
	return removed, len(queue) > 0
}

// SetRegionOrientation turns one region's content to o. It replaces the layout
// of the region's screen with the same slices, this one turned, so it takes
// effect the way [RegionManager.ReplaceLayout] does: every region on that
// screen starts its mode again, in the same mode. A screen still showing the
// region it started with becomes a one-region layout, which "freeze layout"
// then saves.
func (rm *RegionManager) SetRegionOrientation(target string, o driver.Orientation) error {
	r, err := rm.resolveTarget(target)
	if err != nil {
		return err
	}
	if r.Orientation() == o {
		return nil
	}
	for _, scr := range rm.screens {
		if !r.bounds.In(scr.Bounds) {
			continue
		}
		entries, owners := rm.screenEntries(scr, rm.Regions())
		for i := range entries {
			if owners[i] == r {
				entries[i].Orientation = orientationField(o)
			}
		}
		return rm.ReplaceLayout(scr.Name, SlicesFromConfig(entries))
	}
	return fmt.Errorf("region %q spans more than one screen and cannot be turned", r.Name())
}

// RegionForgetter is an optional interface a [Renderer] implements to release
// any state it keeps for a region that was removed by a layout replacement.
type RegionForgetter interface {
	Forget(r *Region)
}
