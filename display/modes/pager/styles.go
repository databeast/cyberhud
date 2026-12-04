package pager

import (
	"fmt"
	"regexp"
)

// styleNamePattern is the regex every registered pager style name must match:
// <capability>-<WxH>, optionally followed by a sub-style suffix. Style names are user-visible (policy values, panel
// aliases), so a typo is caught at startup rather than shipped.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+(-typer|-smooth)?$`)

func init() {
	for _, s := range pagerRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("pager: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}
