package style

import (
	"fmt"
	"regexp"
	"strconv"
)

// gridNamePattern matches a grid style name: capability, refresh class, panel
// size, and an optional variant, e.g. "color-fast-240x240-focus".
var gridNamePattern = regexp.MustCompile(`^(mono|grayscale|color)-(slow|fast)-([0-9]+)x([0-9]+)(?:-([a-z0-9-]+))?$`)

// capabilityPrefix matches any name that starts like a grid name.
var capabilityPrefix = regexp.MustCompile(`^(mono|grayscale|color)-(slow|fast)-`)

// registryProblem panics with a registration mistake. Registries and aliases
// are built at init, so a mistake stops the program before it starts
// (Requirements 12 and 43.2).
func registryProblem(format string, args ...any) {
	panic("style: " + fmt.Sprintf(format, args...))
}

// auditStyleName panics when a style's name and its requirements
// disagree. A grid name must state the capability and size the style requires;
// a name that starts like a grid name but is not one is malformed. Any other
// name is a named style and is not checked.
func auditStyleName(name string, reqs SurfaceRequirements) {
	m := gridNamePattern.FindStringSubmatch(name)
	if m == nil {
		if capabilityPrefix.MatchString(name) {
			registryProblem("style %q starts like a grid name but is not <cap>-<speed>-<W>x<H>[-variant]", name)
		}
		return
	}
	if want := m[1] + "-" + m[2]; reqs.Capability.String() != want {
		registryProblem("style %q requires capability %s, but its name says %s", name, reqs.Capability, want)
	}
	w, _ := strconv.Atoi(m[3])
	h, _ := strconv.Atoi(m[4])
	if reqs.MinWidth != w || reqs.MinHeight != h {
		registryProblem("style %q requires %dx%d, but its name says %dx%d", name, reqs.MinWidth, reqs.MinHeight, w, h)
	}
}
