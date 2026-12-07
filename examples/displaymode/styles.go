package displaymode

import (
	"fmt"
	"regexp"
)

// Snapshot is the mode-specific data consumed by style Build methods.
// In the template it is intentionally empty. A real mode populates it with
// fully resolved domain data (and, for an animated mode, every animated value
// already worked out for this frame), so styles only place it.
type Snapshot struct{}

// styleNamePattern is the regex every registered template style name must
// match: <capability>-<WxH>[-<variant>]. Style names are user-visible (policy
// values, panel aliases), so a typo is caught at startup rather than shipped.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+(-graphics)?$`)

func init() {
	for _, s := range templateRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("displaymode: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}
