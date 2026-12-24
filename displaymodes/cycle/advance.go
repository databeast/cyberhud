package cycle

import (
	"slices"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	hostport "github.com/databeast/cyberhud/runtime"
)

// eligible is every mode the region may show, except cycle itself and the
// modes the catalog keeps out of cycling.
func eligible(ctl hostport.ModeControl, region int) []modeapi.ModeID {
	allowed, _ := ctl.Modes(region)
	var out []modeapi.ModeID
	for _, m := range allowed {
		if string(m) == ModeID {
			continue
		}
		if def, known := catalog.Describe(string(m)); known && def.SkipCycle {
			continue
		}
		out = append(out, m)
	}
	return out
}

// sharedLoop is the one loop all the cycled regions page through. An explicit
// set is taken as given, in order, without cycle itself and without modes no
// cycled region may show. An empty set is every eligible mode of the regions,
// the first region's first.
func sharedLoop(ctl hostport.ModeControl, regions []int, set []string) []modeapi.ModeID {
	var loop []modeapi.ModeID
	if len(set) == 0 {
		for _, region := range regions {
			for _, m := range eligible(ctl, region) {
				if !slices.Contains(loop, m) {
					loop = append(loop, m)
				}
			}
		}
		return loop
	}
	for _, name := range set {
		id := modeapi.ModeID(strings.ToLower(strings.TrimSpace(name)))
		if string(id) == ModeID || slices.Contains(loop, id) {
			continue
		}
		if slices.ContainsFunc(regions, func(region int) bool {
			allowed, _ := ctl.Modes(region)
			return slices.Contains(allowed, id)
		}) {
			loop = append(loop, id)
		}
	}
	return loop
}

// page is what each region shows when the page starts at loop position pos:
// the region in slot i takes the mode i places on, so with three regions and
// six modes the pages are 1-3 and 4-6. The loop wraps, so with five modes and
// two regions the third page is 5-1 and no region sits idle. A region that may
// not show its mode takes the next one it may that is not already on the page.
// Only a loop shorter than the region count repeats a mode. A region with no
// mode to take is left out and keeps what it shows.
func page(ctl hostport.ModeControl, regions []int, loop []modeapi.ModeID, pos int) map[int]modeapi.ModeID {
	out := make(map[int]modeapi.ModeID, len(regions))
	used := map[modeapi.ModeID]bool{}
	n := len(loop)
	if n == 0 {
		return out
	}
	for slot, region := range regions {
		allowed, _ := ctl.Modes(region)
		for k := 0; k < n; k++ {
			m := loop[((pos+slot+k)%n+n)%n]
			if !slices.Contains(allowed, m) || (used[m] && n >= len(regions)) {
				continue
			}
			out[region] = m
			used[m] = true
			break
		}
	}
	return out
}
