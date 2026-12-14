package coordinator

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/driver"
)

// ScreenOrientation is one screen's orientation: the one it shows now, and
// the one it will start with after a restart when that differs.
type ScreenOrientation struct {
	Name    string
	Current driver.Orientation
	// Pending is an orientation chosen while running that swaps the screen's
	// width and height, so it waits for a restart. Empty when there is none.
	Pending driver.Orientation
}

// Wanted is the orientation the screen should have: Pending if set, else
// Current.
func (o ScreenOrientation) Wanted() driver.Orientation {
	if o.Pending != "" {
		return o.Pending
	}
	return o.Current
}

// SwapsSize reports whether the wanted orientation swaps the screen's width
// and height compared with the one it shows now.
func (o ScreenOrientation) SwapsSize() bool {
	return (o.Wanted().Degrees()-o.Current.Degrees()+360)%180 != 0
}

// BindFlushPath attaches the live flush path, which applies orientation
// changes. Like [State.Bind], [State.Reset] detaches it.
func (s *State) BindFlushPath(fp *region.FlushPath) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fp = fp
}

// Orientations lists every screen's orientation. It is empty until the State
// is bound to a live flush path.
func (s *State) Orientations() []ScreenOrientation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.fp == nil {
		return nil
	}
	live := s.fp.Orientations()
	out := make([]ScreenOrientation, 0, len(live))
	for _, l := range live {
		o := ScreenOrientation{Name: l.Name, Current: l.Orientation}
		if p, ok := s.pending[strings.ToLower(l.Name)]; ok {
			o.Pending = p
		}
		out = append(out, o)
	}
	return out
}

// SetRegionOrientation turns one region's content, by index. See
// [region.RegionManager.SetRegionOrientation]. It returns an error until the
// State is bound to a live RegionManager.
func (s *State) SetRegionOrientation(index int, o driver.Orientation) error {
	rm := s.manager()
	if rm == nil {
		return fmt.Errorf("the display is not running, so there is no region to turn")
	}
	return rm.SetRegionOrientation(strconv.Itoa(index), o)
}

// SetOrientation changes a screen's orientation. A change that keeps the
// screen's width and height applies at once and applied is true. A change that
// swaps them is kept as the screen's pending orientation, applied is false, and
// it takes effect after a restart once saved to the config file.
func (s *State) SetOrientation(screen string, o driver.Orientation) (applied bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fp == nil {
		return false, fmt.Errorf("the display is not running, so there is no screen to orient")
	}
	key := strings.ToLower(strings.TrimSpace(screen))
	err = s.fp.SetOrientation(screen, o)
	switch {
	case err == nil:
		delete(s.pending, key)
		return true, nil
	case errors.Is(err, region.ErrOrientationNeedsRestart):
		if s.pending == nil {
			s.pending = map[string]driver.Orientation{}
		}
		s.pending[key] = o
		return false, nil
	default:
		return false, err
	}
}
