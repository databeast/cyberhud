package region

import (
	"image"
	"sort"
	"strings"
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
}

// Slice converts the config form to a Slice.
func (c SliceConfig) Slice() Slice {
	return Slice{
		Alias:  c.Alias,
		Bounds: image.Rect(c.X, c.Y, c.X+c.W, c.Y+c.H),
		Mode:   c.Mode,
		Modes:  append([]string(nil), c.Modes...),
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

// Layouts returns the current layout of every screen whose regions were
// defined by a layout replacement, keyed by screen name, in the form the config
// file stores. A screen still showing the region it started with is left out,
// so freezing a panel that was never sliced writes nothing. Each region's mode
// is the one it is showing or about to show; its allowed modes are included
// only if its layout named them.
func (rm *RegionManager) Layouts() map[string][]SliceConfig {
	regions := rm.Regions()
	out := map[string][]SliceConfig{}
	for _, scr := range rm.screens {
		var entries []SliceConfig
		for _, r := range regions {
			if !r.sliced || !r.bounds.In(scr.Bounds) {
				continue
			}
			local := r.bounds.Sub(scr.Bounds.Min)
			e := SliceConfig{
				X:     local.Min.X,
				Y:     local.Min.Y,
				W:     local.Dx(),
				H:     local.Dy(),
				Alias: r.alias,
				Mode:  r.targetMode(),
			}
			if r.ownModes {
				e.Modes = r.Modes()
			}
			entries = append(entries, e)
		}
		if len(entries) > 0 {
			out[scr.Name] = entries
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
