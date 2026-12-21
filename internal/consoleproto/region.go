package consoleproto

import "strings"

// RegionID is the console's identifier for a region, in <surface>.<n> form
// (main.0, left-aux.0, main.2 on a sliced screen).
type RegionID string

// Label returns the region identifier for a region name. A region named after
// its surface is <surface>.0. A region of a sliced screen is already named
// <surface>.<n>, so it is used as it is.
func Label(name string) RegionID {
	if strings.Contains(name, ".") {
		return RegionID(name)
	}
	return RegionID(name + ".0")
}

// Surface is the surface part of the identifier: "main" for main.0.
func (id RegionID) Surface() string {
	s := string(id)
	if dot := strings.LastIndexByte(s, '.'); dot >= 0 {
		return s[:dot]
	}
	return s
}

// Index is the index part of the identifier: 2 for main.2, 0 when absent or
// not a number.
func (id RegionID) Index() int {
	s := string(id)
	dot := strings.LastIndexByte(s, '.')
	if dot < 0 {
		return 0
	}
	return atoi(s[dot+1:])
}
