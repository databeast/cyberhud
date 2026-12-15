package region

import (
	"image"
	"sort"
	"strings"

	"github.com/databeast/cyberhud/hardware/driver"
)

// SliceConfig is the JSON form of one region of a screen's layout, as it is
// written in the display.layout section of the daemon config file and by
// "freeze layout". Coordinates are screen-local pixels, origin top-left.
type SliceConfig struct {
	X     int      `json:"x"`
	Y     int      `json:"y"`
	W     int      `json:"w"`
	H     int      `json:"h"`
	Alias string   `json:"alias,omitempty"`
	Mode  string   `json:"mode,omitempty"`
	Modes []string `json:"modes,omitempty"`
	// Orientation turns the region's content within its rectangle: "flip",
	// "cw" or "ccw". Omitted means normal.
	Orientation string `json:"orientation,omitempty"`
}

// Slice converts the config form to a Slice.
func (c SliceConfig) Slice() Slice {
	return Slice{
		Alias:       c.Alias,
		Bounds:      image.Rect(c.X, c.Y, c.X+c.W, c.Y+c.H),
		Mode:        c.Mode,
		Modes:       append([]string(nil), c.Modes...),
		Orientation: driver.Orientation(strings.ToLower(strings.TrimSpace(c.Orientation))),
	}
}

// SlicesFromConfig converts a screen's config entries to slices.
func SlicesFromConfig(entries []SliceConfig) []Slice {
	out := make([]Slice, len(entries))
	for i, e := range entries {
		out[i] = e.Slice()
	}
	return out
}

// orientationField is the config form of an orientation: empty for normal.
func orientationField(o driver.Orientation) string {
	if o == driver.OrientationNormal {
		return ""
	}
	return string(o)
}

// screenEntries returns the config form of every region on scr, in region
// order, with the region each entry came from. Each region's mode is the one
// it is showing or about to show; its allowed modes are included only if its
// layout named them.
func (rm *RegionManager) screenEntries(scr ScreenPosition, regions []*Region) ([]SliceConfig, []*Region) {
	var entries []SliceConfig
	var owners []*Region
	for _, r := range regions {
		if !r.bounds.In(scr.Bounds) {
			continue
		}
		local := r.bounds.Sub(scr.Bounds.Min)
		e := SliceConfig{
			X:           local.Min.X,
			Y:           local.Min.Y,
			W:           local.Dx(),
			H:           local.Dy(),
			Alias:       r.alias,
			Mode:        r.targetMode(),
			Orientation: orientationField(r.Orientation()),
		}
		if r.ownModes {
			e.Modes = r.Modes()
		}
		entries = append(entries, e)
		owners = append(owners, r)
	}
	return entries, owners
}

// Layouts returns the current layout of every screen whose regions were
// defined by a layout replacement, keyed by screen name, in the form the config
// file stores. A screen still showing the region it started with is left out,
// so freezing a panel that was never sliced writes nothing.
func (rm *RegionManager) Layouts() map[string][]SliceConfig {
	regions := rm.Regions()
	out := map[string][]SliceConfig{}
	for _, scr := range rm.screens {
		entries, owners := rm.screenEntries(scr, regions)
		var sliced []SliceConfig
		for i, e := range entries {
			if owners[i].sliced {
				sliced = append(sliced, e)
			}
		}
		if len(sliced) > 0 {
			out[scr.Name] = sliced
		}
	}
	return out
}

// sortedScreenNames returns the keys of a layout map in a stable order.
func sortedScreenNames(layouts map[string][]SliceConfig) []string {
	names := make([]string, 0, len(layouts))
	for name := range layouts {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return names
}

// ApplyLayouts replaces the layout of every screen named in layouts, in name
// order. A screen whose layout is invalid keeps its current regions, and its
// error is returned in the map keyed by screen name, so one bad entry does not
// stop the others from applying.
func (rm *RegionManager) ApplyLayouts(layouts map[string][]SliceConfig) map[string]error {
	errs := map[string]error{}
	for _, name := range sortedScreenNames(layouts) {
		if err := rm.ReplaceLayout(name, SlicesFromConfig(layouts[name])); err != nil {
			errs[name] = err
		}
	}
	return errs
}
