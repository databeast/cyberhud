package region

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/regionid"
)

// RegionRef names one region for as long as it exists. It is assigned when
// the region is allocated and never reused, so a ref parsed before a layout
// replacement does not name a different region after it: it names none, and
// using it returns ErrNoRegion (Req 37.3).
type RegionRef struct{ id uint64 }

// IsZero reports whether the ref names no region.
func (r RegionRef) IsZero() bool { return r.id == 0 }

// Ref returns the region's reference.
func (r *Region) Ref() RegionRef { return r.ref }

// assignRef gives r a fresh reference. Called when a region is created.
func (rm *RegionManager) assignRef(r *Region) {
	r.ref = RegionRef{id: rm.nextRef.Add(1)}
}

// ParseRef resolves what a user typed to a region reference, once: a bare
// index; a sliced region's full name (main.1) or an alias; or
// <surface>.<index>, which names the surface's region.
func (rm *RegionManager) ParseRef(arg string) (RegionRef, error) {
	arg = strings.TrimSpace(arg)
	unknown := func() (RegionRef, error) {
		return RegionRef{}, &modeapi.SwitchError{Region: arg, Kind: modeapi.ErrNoRegion,
			Err: fmt.Errorf("unknown region %q; available: %s", arg, rm.availableNames())}
	}
	if idx, ok := regionid.ParseBareInt(arg); ok {
		if r, ok := rm.Region(idx); ok {
			return r.Ref(), nil
		}
		return unknown()
	}
	regions := rm.Regions()
	for _, r := range regions {
		if (strings.Contains(r.Name(), ".") && strings.EqualFold(r.Name(), arg)) ||
			(r.Alias() != "" && strings.EqualFold(r.Alias(), arg)) {
			return r.Ref(), nil
		}
	}
	if id, err := regionid.Parse(strings.ToLower(arg)); err == nil {
		for _, r := range regions {
			if strings.EqualFold(r.Name(), id.Surface) {
				return r.Ref(), nil
			}
		}
	}
	return unknown()
}

// availableNames lists the regions as <surface>.<n> for error messages.
func (rm *RegionManager) availableNames() string {
	regions := rm.Regions()
	if len(regions) == 0 {
		return "(none)"
	}
	names := make([]string, 0, len(regions))
	for i, r := range regions {
		name := r.Name()
		if name == "" {
			name = fmt.Sprint(i)
		}
		if !strings.Contains(name, ".") {
			name += ".0"
		}
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}

// Lookup returns the region ref names, and its current index, or false once
// that region is gone.
func (rm *RegionManager) Lookup(ref RegionRef) (*Region, int, bool) {
	if ref.IsZero() {
		return nil, 0, false
	}
	for i, r := range rm.Regions() {
		if r.ref == ref {
			return r, i, true
		}
	}
	return nil, 0, false
}

func (rm *RegionManager) lookupOrErr(ref RegionRef, mode string) (*Region, error) {
	r, _, ok := rm.Lookup(ref)
	if !ok {
		return nil, &modeapi.SwitchError{Mode: modeapi.ModeID(mode), Kind: modeapi.ErrNoRegion,
			Err: fmt.Errorf("the region no longer exists")}
	}
	return r, nil
}

// SwitchRef is [RegionManager.Switch] for a region reference.
func (rm *RegionManager) SwitchRef(ref RegionRef, mode modeapi.ModeID, cause modeapi.SwitchCause) (modeapi.ModeID, error) {
	id := normalizeMode(string(mode))
	r, err := rm.lookupOrErr(ref, id)
	if err != nil {
		return "", err
	}
	return modeapi.ModeID(id), rm.switchRegion(r, id, cause)
}

// NextRef is [RegionManager.Next] for a region reference.
func (rm *RegionManager) NextRef(ref RegionRef) (modeapi.ModeID, error) {
	return rm.stepRef(ref, nextMode)
}

// PrevRef is [RegionManager.Prev] for a region reference.
func (rm *RegionManager) PrevRef(ref RegionRef) (modeapi.ModeID, error) {
	return rm.stepRef(ref, prevMode)
}

func (rm *RegionManager) stepRef(ref RegionRef, pick func(*Region) (string, error)) (modeapi.ModeID, error) {
	r, err := rm.lookupOrErr(ref, "")
	if err != nil {
		return "", err
	}
	m, err := rm.stepRegion(r, pick)
	return modeapi.ModeID(m), err
}
