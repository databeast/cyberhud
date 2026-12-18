// Package version holds the build's version. The Makefile sets it at link
// time from VERSION:
//
//	-ldflags "-X github.com/databeast/cyberhud/internal/version.Version=1.2.3"
package version

import "strings"

// Version is the version the linker set, or empty for a plain go build.
var Version string

// maxLen caps the reported version, so a bad -X value can't flood a display.
const maxLen = 64

// String returns the build version, or "dev" when none was set.
func String() string {
	v := strings.TrimSpace(Version)
	if v == "" {
		return "dev"
	}
	if len(v) > maxLen {
		return v[:maxLen]
	}
	return v
}
