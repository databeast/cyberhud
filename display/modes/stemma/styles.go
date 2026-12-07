package stemma

import (
	"fmt"
	"regexp"
)

// styleNamePattern is the regex every registered stemma style name must
// match: <capability>-<WxH>, with an optional variant suffix. Style names are
// user-visible (policy values, panel aliases), so a typo is caught at startup
// rather than shipped.
var styleNamePattern = regexp.MustCompile(`^(mono-fast-|mono-slow-|grayscale-fast-|grayscale-slow-|color-fast-|color-slow-)\d+x\d+(-compact)?$`)

func init() {
	for _, s := range stemmaRegistry.Enumerate() {
		if !styleNamePattern.MatchString(s.Name()) {
			panic(fmt.Sprintf("stemma: invalid style name %q does not match expected pattern %s", s.Name(), styleNamePattern.String()))
		}
	}
}
